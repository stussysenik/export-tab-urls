const api = typeof browser !== "undefined" ? browser : chrome;

const formatSelect = document.getElementById("format");
const enrichCheckbox = document.getElementById("enrich");
const exportBtn = document.getElementById("exportBtn");
const copyBtn = document.getElementById("copyBtn");
const statusDiv = document.getElementById("status");
const tabCountDiv = document.getElementById("tabCount");

// Show tab count on popup open.
api.runtime.sendMessage({ action: "collectTabs" }).then((windows) => {
  if (!windows) return;
  const totalTabs = windows.reduce((sum, w) => sum + w.tabs.length, 0);
  const totalWindows = windows.length;
  tabCountDiv.textContent = `${totalTabs} tabs across ${totalWindows} windows`;
}).catch(() => {
  tabCountDiv.textContent = "could not count tabs";
});

function showStatus(msg, isError = false) {
  statusDiv.textContent = msg;
  statusDiv.style.color = isError ? "#e53e3e" : "#38a169";
  setTimeout(() => {
    statusDiv.textContent = "";
  }, 3000);
}

async function doExport(copyToClipboard = true) {
  const format = formatSelect.value;
  const enrich = enrichCheckbox.checked;

  exportBtn.disabled = true;
  copyBtn.disabled = true;
  statusDiv.textContent = "Exporting...";
  statusDiv.style.color = "#666";

  try {
    const resp = await api.runtime.sendMessage({
      action: "export",
      format,
      enrich,
    });

    if (resp && resp.status === "ok" && resp.data) {
      if (copyToClipboard) {
        await navigator.clipboard.writeText(resp.data.formatted);
        showStatus("Copied to clipboard!");
      } else {
        console.log(resp.data.formatted);
        showStatus("Logged to console");
      }
    } else {
      showStatus((resp && resp.error) || "Export failed", true);
    }
  } catch (e) {
    showStatus(e.message, true);
  } finally {
    exportBtn.disabled = false;
    copyBtn.disabled = false;
  }
}

exportBtn.addEventListener("click", () => doExport(true));
copyBtn.addEventListener("click", () => doExport(false));

// Restore last-used format from storage.
try {
  api.storage.local.get(["format", "enrich"]).then((data) => {
    if (data.format) formatSelect.value = data.format;
    if (data.enrich !== undefined) enrichCheckbox.checked = data.enrich;
  });
} catch (e) {
  // storage not available
}

// Save preferences on change.
formatSelect.addEventListener("change", () => {
  try { api.storage.local.set({ format: formatSelect.value }); } catch (e) {}
});
enrichCheckbox.addEventListener("change", () => {
  try { api.storage.local.set({ enrich: enrichCheckbox.checked }); } catch (e) {}
});
