// Cross-browser compat: Firefox uses `browser.*` with Promises, Chrome uses `chrome.*` with callbacks.
const api = typeof browser !== "undefined" ? browser : chrome;

const NATIVE_HOST = "com.s3nik.export_tab_urls";

// Collect all tab and window data from the browser.
async function collectTabData() {
  const windows = await api.windows.getAll({ populate: true });
  let groups = [];
  try {
    if (api.tabGroups) {
      groups = await api.tabGroups.query({});
    }
  } catch (e) {
    // tabGroups not available (Safari, older Firefox)
  }

  return windows.map((w) => ({
    id: w.id,
    focused: w.focused,
    incognito: w.incognito || false,
    tabs: w.tabs.map((t) => ({
      id: t.id,
      url: t.url || "",
      title: t.title || "",
      favIconUrl: t.favIconUrl || "",
      pinned: t.pinned || false,
      active: t.active || false,
      groupId: t.groupId ?? -1,
      windowId: t.windowId,
      index: t.index,
      openerTabId: t.openerTabId || 0,
      status: t.status || "complete",
      discarded: t.discarded || false,
      incognito: t.incognito || false,
      lastAccessed: t.lastAccessed || 0,
    })),
    groups: groups
      .filter((g) => g.windowId === w.id)
      .map((g) => ({
        id: g.id,
        title: g.title || "",
        color: g.color || "",
        collapsed: g.collapsed || false,
        windowId: g.windowId,
      })),
  }));
}

// Send tab data to the native messaging host for processing.
async function exportTabs(format = "text", enrich = true) {
  const windows = await collectTabData();
  const message = {
    action: "export",
    payload: { format, enrich, windows },
  };

  // Firefox `browser.runtime.sendNativeMessage` returns a Promise.
  // Chrome `chrome.runtime.sendNativeMessage` uses a callback.
  if (typeof browser !== "undefined") {
    return browser.runtime.sendNativeMessage(NATIVE_HOST, message);
  }

  return new Promise((resolve, reject) => {
    chrome.runtime.sendNativeMessage(NATIVE_HOST, message, (response) => {
      if (chrome.runtime.lastError) {
        reject(new Error(chrome.runtime.lastError.message));
        return;
      }
      resolve(response);
    });
  });
}

// Fallback: export without native host (pure JS, limited formatting).
async function exportTabsFallback(format = "text") {
  const windows = await collectTabData();
  let output = "";

  if (format === "json") {
    output = JSON.stringify({ windows, exportedAt: new Date().toISOString() }, null, 2);
  } else if (format === "csv") {
    output = "window_id,index,title,url,pinned,active\n";
    for (const w of windows) {
      for (const tab of w.tabs) {
        const title = tab.title.replace(/"/g, '""');
        output += `${w.id},${tab.index},"${title}",${tab.url},${tab.pinned},${tab.active}\n`;
      }
    }
  } else if (format === "markdown") {
    output = "# Browser Tabs Export\n\n";
    for (const w of windows) {
      output += `## Window ${w.id}${w.focused ? " (focused)" : ""}\n\n`;
      w.tabs.forEach((tab, i) => {
        output += `${i + 1}. [${tab.title || tab.url}](${tab.url})\n`;
      });
      output += "\n";
    }
  } else {
    for (const w of windows) {
      output += `Window ${w.id}${w.focused ? " (focused)" : ""}\n`;
      for (const tab of w.tabs) {
        const flags = [];
        if (tab.pinned) flags.push("pinned");
        if (tab.active) flags.push("active");
        const suffix = flags.length ? ` (${flags.join(", ")})` : "";
        output += `  ${tab.title || tab.url} — ${tab.url}${suffix}\n`;
      }
      output += "\n";
    }
  }

  return { status: "ok", action: "export", data: { formatted: output } };
}

// Copy text to clipboard.
async function copyToClipboard(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch (e) {
    // Fallback: create a temporary textarea in an offscreen document or tab
    console.warn("Clipboard API not available, text logged to console instead");
    console.log(text);
    return false;
  }
}

// Keyboard shortcut handler.
api.commands.onCommand.addListener(async (command) => {
  if (command === "export-tabs") {
    try {
      const resp = await exportTabs("text", false);
      if (resp.status === "ok") {
        await copyToClipboard(resp.data.formatted);
      }
    } catch (e) {
      const resp = await exportTabsFallback("text");
      await copyToClipboard(resp.data.formatted);
    }
  }
});

// Context menu.
api.runtime.onInstalled.addListener(() => {
  api.contextMenus.create({
    id: "export-tabs-text",
    title: "Export All Tabs (Text)",
    contexts: ["browser_action"],
  });
  api.contextMenus.create({
    id: "export-tabs-json",
    title: "Export All Tabs (JSON)",
    contexts: ["browser_action"],
  });
  api.contextMenus.create({
    id: "export-tabs-markdown",
    title: "Export All Tabs (Markdown)",
    contexts: ["browser_action"],
  });
});

api.contextMenus.onClicked.addListener(async (info) => {
  const formatMap = {
    "export-tabs-text": "text",
    "export-tabs-json": "json",
    "export-tabs-markdown": "markdown",
  };
  const format = formatMap[info.menuItemId];
  if (!format) return;

  try {
    const resp = await exportTabs(format, false);
    if (resp.status === "ok") {
      await copyToClipboard(resp.data.formatted);
    }
  } catch (e) {
    const resp = await exportTabsFallback(format);
    await copyToClipboard(resp.data.formatted);
  }
});

// Messages from popup.
api.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  if (msg.action === "export") {
    exportTabs(msg.format || "text", msg.enrich || false)
      .then(sendResponse)
      .catch(async (e) => {
        const resp = await exportTabsFallback(msg.format || "text");
        sendResponse(resp);
      });
    return true; // async response
  }
  if (msg.action === "collectTabs") {
    collectTabData().then(sendResponse);
    return true;
  }
});
