package whatsapp

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"go.mau.fi/whatsmeow"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
)

// ContactSyncService handles contact synchronization with WhatsApp
type ContactSyncService struct {
	client      *whatsmeow.Client
	messageRepo ports.MessageRepository
	logger      zerolog.Logger
}

// NewContactSyncService creates a new contact sync service
func NewContactSyncService(client *whatsmeow.Client, messageRepo ports.MessageRepository, logger zerolog.Logger) *ContactSyncService {
	return &ContactSyncService{
		client:      client,
		messageRepo: messageRepo,
		logger:      logger.With().Str("component", "contact-sync").Logger(),
	}
}

// SyncContacts performs a full contact synchronization
func (s *ContactSyncService) SyncContacts(ctx context.Context, syncType string) (*entities.ContactSyncLog, error) {
	syncLog := &entities.ContactSyncLog{
		SyncType:  syncType,
		Status:    "started",
		StartedAt: time.Now(),
	}

	// Log sync start
	if err := s.messageRepo.LogContactSync(ctx, syncLog); err != nil {
		s.logger.Error().Err(err).Msg("Failed to log sync start")
	}

	defer func() {
		syncLog.CompletedAt = &[]time.Time{time.Now()}[0]
		syncLog.Duration = syncLog.CompletedAt.Sub(syncLog.StartedAt).Milliseconds()
		if err := s.messageRepo.LogContactSync(ctx, syncLog); err != nil {
			s.logger.Error().Err(err).Msg("Failed to log sync completion")
		}
	}()

	// Get contacts from WhatsApp
	whatsappContacts, err := s.getWhatsAppContacts(ctx)
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = err.Error()
		s.logger.Error().Err(err).Msg("Failed to get WhatsApp contacts")
		return syncLog, err
	}

	syncLog.ContactsFound = len(whatsappContacts)
	s.logger.Info().Int("contacts_found", len(whatsappContacts)).Msg("Retrieved contacts from WhatsApp")

	// Get existing contacts from database
	existingContacts, err := s.messageRepo.GetContacts(ctx, 0, 0)
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = err.Error()
		s.logger.Error().Err(err).Msg("Failed to get existing contacts")
		return syncLog, err
	}

	// Create map for quick lookup
	existingContactMap := make(map[string]*entities.Contact)
	for i := range existingContacts {
		existingContactMap[existingContacts[i].JID] = &existingContacts[i]
	}

	// Process contacts
	var contactsToUpsert []entities.Contact
	var added, updated int

	for _, waContact := range whatsappContacts {
		contact := s.convertWhatsAppContact(waContact)

		if existing, exists := existingContactMap[contact.JID]; exists {
			// Check if contact needs update
			if s.hasContactChanged(existing, &contact) {
				contact.ID = existing.ID
				contact.CreatedAt = existing.CreatedAt
				contact.SyncStatus = "synced"
				contact.LastSyncAt = &[]time.Time{time.Now()}[0]
				contactsToUpsert = append(contactsToUpsert, contact)
				updated++
			}
		} else {
			// New contact
			contact.SyncStatus = "synced"
			contact.LastSyncAt = &[]time.Time{time.Now()}[0]
			contactsToUpsert = append(contactsToUpsert, contact)
			added++
		}
	}

	// Bulk upsert contacts
	if len(contactsToUpsert) > 0 {
		if err := s.messageRepo.BulkUpsertContacts(ctx, contactsToUpsert); err != nil {
			syncLog.Status = "failed"
			syncLog.ErrorMessage = err.Error()
			s.logger.Error().Err(err).Msg("Failed to upsert contacts")
			return syncLog, err
		}
	}

	// Mark missing contacts as outdated (optional)
	if syncType == "full" {
		removed, err := s.markMissingContactsAsOutdated(ctx, whatsappContacts, existingContacts)
		if err != nil {
			s.logger.Warn().Err(err).Msg("Failed to mark missing contacts as outdated")
		} else {
			syncLog.ContactsRemoved = removed
		}
	}

	syncLog.ContactsAdded = added
	syncLog.ContactsUpdated = updated
	syncLog.Status = "completed"

	s.logger.Info().
		Int("added", added).
		Int("updated", updated).
		Int("removed", syncLog.ContactsRemoved).
		Msg("Contact sync completed successfully")

	return syncLog, nil
}

// getWhatsAppContacts retrieves contacts from WhatsApp
func (s *ContactSyncService) getWhatsAppContacts(ctx context.Context) ([]WhatsAppContact, error) {
	if !s.client.IsConnected() {
		return nil, fmt.Errorf("WhatsApp client is not connected")
	}

	// Get contacts from WhatsApp
	contacts, err := s.client.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts from WhatsApp: %w", err)
	}

	var whatsappContacts []WhatsAppContact
	for jid, contact := range contacts {
		whatsappContacts = append(whatsappContacts, WhatsAppContact{
			JID:          jid.String(),
			PhoneNumber:  jid.User,
			Name:         contact.FullName,
			PushName:     contact.PushName,
			BusinessName: contact.BusinessName,
		})
	}

	return whatsappContacts, nil
}

// convertWhatsAppContact converts WhatsApp contact to database entity
func (s *ContactSyncService) convertWhatsAppContact(waContact WhatsAppContact) entities.Contact {
	contact := entities.Contact{
		JID:         waContact.JID,
		PhoneNumber: waContact.PhoneNumber,
		Name:        waContact.Name,
		PushName:    waContact.PushName,
		IsBusiness:  waContact.BusinessName != "",
	}

	// Generate contact hash for change detection
	contact.ContactHash = s.generateContactHash(contact)

	return contact
}

// hasContactChanged checks if a contact has changed
func (s *ContactSyncService) hasContactChanged(existing *entities.Contact, new *entities.Contact) bool {
	return existing.ContactHash != new.ContactHash ||
		existing.Name != new.Name ||
		existing.PushName != new.PushName ||
		existing.IsBusiness != new.IsBusiness
}

// generateContactHash generates a hash for contact change detection
func (s *ContactSyncService) generateContactHash(contact entities.Contact) string {
	data := fmt.Sprintf("%s|%s|%s|%t",
		contact.Name, contact.PushName, contact.PhoneNumber, contact.IsBusiness)
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("%x", hash)
}

// markMissingContactsAsOutdated marks contacts not found in WhatsApp as outdated
func (s *ContactSyncService) markMissingContactsAsOutdated(ctx context.Context, whatsappContacts []WhatsAppContact, existingContacts []entities.Contact) (int, error) {
	whatsappJIDs := make(map[string]bool)
	for _, waContact := range whatsappContacts {
		whatsappJIDs[waContact.JID] = true
	}

	var removed int
	for _, existing := range existingContacts {
		if !whatsappJIDs[existing.JID] && existing.SyncStatus != "outdated" {
			if err := s.messageRepo.UpdateContactSyncStatus(ctx, existing.JID, "outdated", time.Now()); err != nil {
				s.logger.Warn().Err(err).Str("jid", existing.JID).Msg("Failed to mark contact as outdated")
			} else {
				removed++
			}
		}
	}

	return removed, nil
}

// BackupContact creates a backup of a contact
func (s *ContactSyncService) BackupContact(ctx context.Context, contactJID string, backupType string, description string) error {
	// Get contact
	contact, err := s.messageRepo.GetContact(ctx, contactJID)
	if err != nil {
		return fmt.Errorf("failed to get contact: %w", err)
	}

	// Serialize contact data
	backupData, err := json.Marshal(contact)
	if err != nil {
		return fmt.Errorf("failed to serialize contact data: %w", err)
	}

	// Get latest version number
	existingBackups, err := s.messageRepo.GetContactBackups(ctx, contact.ID)
	if err != nil {
		return fmt.Errorf("failed to get existing backups: %w", err)
	}

	version := 1
	if len(existingBackups) > 0 {
		version = existingBackups[0].Version + 1
	}

	// Create backup
	backup := &entities.ContactBackup{
		ContactID:   contact.ID,
		BackupData:  string(backupData),
		BackupType:  backupType,
		Version:     version,
		Description: description,
	}

	return s.messageRepo.CreateContactBackup(ctx, backup)
}

// RestoreContact restores a contact from backup
func (s *ContactSyncService) RestoreContact(ctx context.Context, backupID uint) (*entities.Contact, error) {
	return s.messageRepo.RestoreContactFromBackup(ctx, backupID)
}

// CreateDefaultGroups creates default contact groups
func (s *ContactSyncService) CreateDefaultGroups(ctx context.Context) error {
	defaultGroups := []entities.ContactGroup{
		{
			Name:        "Favorites",
			Description: "Favorite contacts",
			Color:       "#FFD700",
			Icon:        "star",
			IsSystem:    true,
		},
		{
			Name:        "Business",
			Description: "Business contacts",
			Color:       "#4CAF50",
			Icon:        "business",
			IsSystem:    true,
		},
		{
			Name:        "Family",
			Description: "Family members",
			Color:       "#E91E63",
			Icon:        "family",
			IsSystem:    false,
		},
		{
			Name:        "Friends",
			Description: "Friends and personal contacts",
			Color:       "#2196F3",
			Icon:        "people",
			IsSystem:    false,
		},
	}

	for _, group := range defaultGroups {
		if err := s.messageRepo.SaveContactGroup(ctx, &group); err != nil {
			s.logger.Warn().Err(err).Str("group", group.Name).Msg("Failed to create default group")
		}
	}

	return nil
}

// WhatsAppContact represents a contact from WhatsApp
type WhatsAppContact struct {
	JID          string `json:"jid"`
	PhoneNumber  string `json:"phone_number"`
	Name         string `json:"name"`
	PushName     string `json:"push_name"`
	BusinessName string `json:"business_name"`
}
