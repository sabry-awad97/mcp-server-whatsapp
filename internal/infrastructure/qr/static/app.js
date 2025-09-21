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
          statusEl.className =
            "px-4 py-3 rounded-xl text-center font-medium text-sm bg-green-100 text-green-800 border border-green-200";
          statusEl.innerHTML = `
                        <div class="flex items-center justify-center gap-2">
                            <div class="text-lg">✅</div>
                            <span>Connected successfully!</span>
                        </div>
                    `;
          clearInterval(statusCheckInterval);
          clearInterval(countdownInterval);
          setTimeout(() => {
            window.close();
          }, 3000);
          break;
        case "expired":
          statusEl.className =
            "px-4 py-3 rounded-xl text-center font-medium text-sm bg-red-100 text-red-800 border border-red-200";
          statusEl.innerHTML = `
                        <div class="flex items-center justify-center gap-2">
                            <div class="text-lg">⏰</div>
                            <span>QR code expired. Please refresh.</span>
                        </div>
                    `;
          clearInterval(statusCheckInterval);
          clearInterval(countdownInterval);
          break;
        case "scanning":
        default:
          statusEl.className =
            "px-4 py-3 rounded-xl text-center font-medium text-sm bg-yellow-100 text-yellow-800 border border-yellow-200";
          statusEl.innerHTML = `
                        <div class="flex items-center justify-center gap-2">
                            <div class="w-4 h-4 border-2 border-yellow-600 border-t-transparent rounded-full animate-spin"></div>
                            <span>Waiting for scan...</span>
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
