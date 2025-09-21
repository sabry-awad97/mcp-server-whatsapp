let statusCheckInterval;
let countdownInterval;
let timeLeft = 120; // 2 minutes

function checkStatus() {
  fetch("/api/status")
    .then((response) => response.json())
    .then((data) => {
      const statusEl = document.getElementById("status");

      // Update status classes and content
      switch (data.status) {
        case "connected":
          statusEl.className = "px-4 py-3 rounded-xl text-center font-medium shadow-lg border-2 bg-green-50 text-green-800 border-green-200";
          statusEl.innerHTML = `
            <div class="flex items-center justify-center gap-3">
              <div class="text-2xl animate-bounce">✅</div>
              <div class="flex flex-col">
                <span class="text-base font-semibold">Authentication Successful</span>
                <span class="text-xs opacity-75 mt-1">WhatsApp account successfully linked</span>
              </div>
            </div>
            <div class="mt-3 w-full bg-green-200 rounded-full h-1.5">
              <div class="bg-gradient-to-r from-green-400 to-green-600 h-1.5 rounded-full w-full transition-all duration-1000"></div>
            </div>
          `;
          clearInterval(statusCheckInterval);
          clearInterval(countdownInterval);
          setTimeout(() => {
            window.close();
          }, 3000);
          break;
        case "expired":
          statusEl.className = "px-4 py-3 rounded-xl text-center font-medium shadow-lg border-2 bg-red-50 text-red-800 border-red-200";
          statusEl.innerHTML = `
            <div class="flex items-center justify-center gap-3">
                <div class="text-2xl animate-pulse">⏰</div>
                <div class="flex flex-col">
                  <span class="text-base font-semibold">Authentication Expired</span>
                  <span class="text-xs opacity-75 mt-1">Please refresh to generate a new QR code</span>
                </div>
            </div>
            <div class="mt-3 w-full bg-red-200 rounded-full h-1.5">
              <div class="bg-gradient-to-r from-red-400 to-red-600 h-1.5 rounded-full w-full"></div>
            </div>
          `;
          clearInterval(statusCheckInterval);
          clearInterval(countdownInterval);
          break;
        case "scanning":
        default:
          statusEl.className =
            "px-4 py-3 rounded-xl text-center font-medium shadow-lg border-2 bg-yellow-50 text-yellow-800 border-yellow-200";
          statusEl.innerHTML = `
            <div class="flex items-center justify-center gap-3">
              <div class="relative">
                <div class="w-6 h-6 border-3 border-yellow-400 border-t-yellow-600 rounded-full animate-spin"></div>
                <div class="absolute inset-0 w-6 h-6 border-3 border-transparent border-b-yellow-300 rounded-full animate-pulse"></div>
              </div>
              <div class="flex flex-col">
                <span class="text-base font-semibold">Awaiting Authentication</span>
                <span class="text-xs opacity-75 mt-1">Please scan the QR code with your device</span>
              </div>
            </div>
            <div class="mt-3 w-full bg-yellow-200 rounded-full h-1.5">
              <div class="bg-gradient-to-r from-yellow-400 to-yellow-600 h-1.5 rounded-full animate-pulse" style="width: 60%"></div>
            </div>
          `;
          break;
      }
    })
    .catch((err) => console.error("Status check failed:", err));
}

function updateCountdown() {
  const countdownEl = document.getElementById("countdown");
  if (countdownEl) {
    countdownEl.textContent = timeLeft;

    if (timeLeft <= 0) {
      clearInterval(countdownInterval);
      clearInterval(statusCheckInterval);
      document.getElementById("status").className = "status expired";
      document.getElementById("status").innerHTML =
        "⏰ QR code expired. Please refresh.";
    } else {
      timeLeft--;
    }
  }
}

function refreshPage() {
  window.location.reload();
}

// Initialize when page loads
document.addEventListener("DOMContentLoaded", function () {
  // Check status every 2 seconds
  statusCheckInterval = setInterval(checkStatus, 2000);

  // Update countdown every second
  countdownInterval = setInterval(updateCountdown, 1000);

  // Auto-refresh QR code when countdown reaches 0
  setTimeout(() => {
    if (document.getElementById("status").classList.contains("scanning")) {
      refreshPage();
    }
  }, 120000); // 2 minutes
});
