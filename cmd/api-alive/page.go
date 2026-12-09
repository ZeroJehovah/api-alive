package main

const indexHTML = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link id="favicon" rel="icon" type="image/svg+xml">
  <title>API Alive</title>
  <style>
    :root {
      color-scheme: light;
      --bg: #f5f7fb;
      --panel: #ffffff;
      --text: #1b2330;
      --muted: #667085;
      --line: #d9e0ea;
      --accent: #0f766e;
      --accent-dark: #115e59;
      --danger: #b42318;
      --ok: #067647;
      --warn: #b54708;
      --shadow: 0 18px 50px rgba(31, 41, 55, .10);
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      background: var(--bg);
      color: var(--text);
      letter-spacing: 0;
    }
    button, input, select { font: inherit; }
    button {
      border: 1px solid transparent;
      background: var(--accent);
      color: white;
      border-radius: 6px;
      min-height: 36px;
      padding: 0 12px;
      cursor: pointer;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 6px;
      white-space: nowrap;
    }
    button:hover { background: var(--accent-dark); }
    button.secondary {
      background: #fff;
      color: var(--text);
      border-color: var(--line);
    }
    button.secondary:hover { background: #f8fafc; }
    button:disabled { opacity: .55; cursor: default; }
    button.table-action {
      min-height: 26px;
      padding: 0 8px;
      font-size: 12px;
    }
    input, select {
      width: 100%;
      min-height: 36px;
      border: 1px solid var(--line);
      border-radius: 6px;
      background: #fff;
      color: var(--text);
      padding: 7px 10px;
      outline: none;
    }
    input:focus, select:focus { border-color: var(--accent); box-shadow: 0 0 0 3px rgba(15, 118, 110, .12); }
    label { font-size: 12px; color: var(--muted); display: grid; gap: 6px; }
    .app { max-width: 1280px; margin: 0 auto; padding: 24px; }
    .top {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 18px;
      margin-bottom: 18px;
    }
    .brand h1 { margin: 0; font-size: 26px; line-height: 1.15; }
    .brand p { margin: 6px 0 0; color: var(--muted); font-size: 13px; }
    .status { min-width: 240px; text-align: right; color: var(--muted); font-size: 13px; }
    .status strong { color: var(--text); }
    .grid {
      display: grid;
      grid-template-columns: 320px minmax(0, 1fr);
      gap: 18px;
      align-items: start;
    }
    .grid > .panel { min-width: 0; }
    .panel {
      background: var(--panel);
      border: 1px solid var(--line);
      border-radius: 8px;
      box-shadow: var(--shadow);
    }
    .panel header {
      min-height: 52px;
      padding: 10px 16px;
      border-bottom: 1px solid var(--line);
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
    }
    .panel h2 { margin: 0; font-size: 15px; }
    .panel .body { padding: 16px; }
    .header-actions { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 8px; }
    .header-actions button {
      min-height: 30px;
      padding: 0 10px;
      font-size: 12px;
    }
    .alert-button {
      border-color: var(--line);
      background: #fff;
      color: var(--text);
    }
    .alert-button::before {
      content: "";
      width: 7px;
      height: 7px;
      border-radius: 999px;
      background: var(--muted);
      flex: 0 0 auto;
    }
    .alert-button:hover { background: #f8fafc; }
    .alert-button.alert-on {
      color: var(--ok);
      border-color: transparent;
      background: transparent;
      min-height: 0;
      padding: 0;
      cursor: default;
      pointer-events: none;
    }
    .alert-button.alert-on:hover { background: transparent; }
    .alert-button.alert-on::before { background: var(--ok); }
    .alert-button.alert-blocked {
      color: var(--warn);
      border-color: rgba(181, 71, 8, .35);
      background: rgba(181, 71, 8, .08);
    }
    .alert-button.alert-blocked::before { background: var(--warn); }
    .alert-button.alert-request::before { background: #2563eb; }
    .alert-button.alert-unavailable { color: var(--muted); }
    .models-actions { flex: 1 1 auto; min-width: 0; }
    .selection-count { margin-right: auto; }
    .settings { display: grid; gap: 10px; }
    .settings .row { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
    .settings label { gap: 5px; }
    .settings input, .settings button {
      min-height: 30px;
      padding: 0 10px;
      font-size: 12px;
    }
    .toolbar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      margin-bottom: 12px;
    }
    .toolbar .actions { display: flex; flex-wrap: wrap; gap: 8px; }
    .toolbar button {
      min-height: 30px;
      padding: 0 10px;
      font-size: 12px;
    }
    .add-form { display: grid; grid-template-columns: minmax(180px, 1fr) minmax(96px, 140px) auto; gap: 8px; flex: 1 1 430px; }
    .add-form input, .add-form button, .add-form select {
      min-height: 30px;
      padding: 0 10px;
      font-size: 12px;
    }
    [hidden] { display: none !important; }
    table { width: 100%; border-collapse: collapse; table-layout: fixed; }
    th, td {
      padding: 6px 8px;
      border-bottom: 1px solid var(--line);
      text-align: left;
      vertical-align: middle;
      font-size: 12px;
    }
    th { color: var(--muted); font-weight: 600; background: #fbfcfe; }
    td.model { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; overflow-wrap: anywhere; }
    .model-table th, .model-table td { padding: 4px 6px; height: 30px; }
    .model-table .model-heading { width: 30ch; }
    .model-table th.check, .model-table td.check { padding-left: 0; padding-right: 0; text-align: center; }
    .model-table input[type="checkbox"] { width: 16px; height: 16px; min-height: 16px; padding: 0; margin: 0 auto; display: block; }
    .model-table button.table-action { min-height: 24px; padding: 0 7px; }
    .attempt-limit-control { position: relative; display: block; width: 62px; min-width: 62px; }
    .attempt-limit-control::after {
      content: "";
      position: absolute;
      top: 50%;
      right: 8px;
      width: 6px;
      height: 6px;
      border-right: 1.5px solid var(--muted);
      border-bottom: 1.5px solid var(--muted);
      transform: translateY(-70%) rotate(45deg);
      pointer-events: none;
    }
    .attempt-limit-select { width: 100%; min-width: 0; min-height: 24px; padding: 0 18px 0 8px; text-align: left; text-align-last: left; font-size: 12px; background: #fff; appearance: none; -webkit-appearance: none; }
    .model-editor .model-heading { width: auto; }
    .editor-actions { width: 76px; }
    .check { width: 34px; }
    .drag { width: 42px; }
    .result { width: 118px; }
    .progress { width: 78px; }
    .attempt-limit { width: 76px; }
    .result-time { width: 154px; }
    .row-actions { width: 108px; }
    .row-action-group { display: flex; gap: 4px; align-items: center; }
    .model-groups { display: grid; gap: 12px; }
    .model-group {
      border: 1px solid var(--line);
      border-radius: 8px;
      overflow: hidden;
      background: #fff;
      transition: border-color .18s ease, box-shadow .18s ease;
    }
    .model-group.drop-target {
      border-color: rgba(37, 99, 235, .45);
      box-shadow: inset 0 0 0 1px rgba(37, 99, 235, .18);
    }
    .model-group.group-drop-target {
      border-color: rgba(15, 118, 110, .48);
      box-shadow: inset 0 0 0 1px rgba(15, 118, 110, .18);
    }
    .model-group.group-dragging { opacity: .55; }
    .model-group-header {
      min-height: 38px;
      padding: 6px 8px;
      display: flex;
      align-items: center;
      gap: 8px;
      background: #fbfcfe;
      border-bottom: 1px solid var(--line);
    }
    .model-group-header.collapsed { border-bottom-color: transparent; }
    .model-group-header[data-toggle-header] { cursor: pointer; }
    .model-group-body {
      height: auto;
      opacity: 1;
      overflow: hidden;
      transition: height .22s ease, opacity .18s ease;
    }
    .model-group-body.collapsed {
      opacity: 0;
    }
    .model-group-body.animating { will-change: height, opacity; }
    .model-group-body-inner {
      min-height: 0;
      overflow: hidden;
    }
    .group-toggle {
      width: 26px;
      min-width: 26px;
      min-height: 26px;
      padding: 0;
      border-color: var(--line);
      background: #fff;
      color: var(--text);
    }
    .group-toggle:hover { background: #f8fafc; }
    .group-drag-handle {
      width: 26px;
      height: 24px;
      border: 1px solid var(--line);
      border-radius: 6px;
      background: #fff;
      color: var(--muted);
      cursor: grab;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      user-select: none;
      touch-action: none;
      font-size: 14px;
    }
    .group-drag-handle:active { cursor: grabbing; }
    .group-title {
      min-width: 0;
      flex: 1 1 auto;
      display: flex;
      align-items: center;
      gap: 8px;
      font-weight: 700;
      font-size: 13px;
      line-height: 18px;
    }
    .group-title .group-name {
      display: inline-flex;
      align-items: center;
      min-height: 18px;
      line-height: 18px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .provider-icon-host {
      flex: 0 0 auto;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 18px;
      height: 18px;
      line-height: 0;
    }
    .provider-icon {
      flex: 0 0 auto;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 18px;
      height: 18px;
      line-height: 0;
      transform: translateY(1px);
    }
    .provider-icon svg { display: block; width: 18px; height: 18px; fill: currentColor; }
    .provider-icon[data-provider-icon="codex"] { color: #111827; }
    .provider-icon[data-provider-icon="claude"] { color: #d97757; }
    .group-count {
      display: inline-flex;
      align-items: center;
      min-height: 18px;
      line-height: 18px;
      color: var(--muted);
      font-weight: 500;
    }
    .group-stats {
      margin-left: auto;
      display: flex;
      align-items: center;
      justify-content: flex-end;
      gap: 8px;
      font-size: 12px;
      white-space: nowrap;
    }
    .group-stat-success { color: var(--ok); }
    .group-stat-failed { color: var(--danger); }
    .group-stat-running { color: #1d4ed8; }
    .group-stat-empty { color: #cbd5e1; }
    .group-select-checkbox {
      width: 16px;
      height: 16px;
      min-height: 16px;
      padding: 0;
      margin: 0 auto;
      display: block;
    }
    .group-name-input { max-width: 260px; min-height: 28px; padding: 0 8px; font-size: 12px; font-weight: 600; }
    .group-provider-select { width: 96px; min-height: 28px; padding: 0 8px; font-size: 12px; }
    .drag-handle {
      width: 26px;
      height: 24px;
      border: 1px solid var(--line);
      border-radius: 6px;
      background: #fff;
      color: var(--muted);
      cursor: grab;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      user-select: none;
      touch-action: none;
    }
    .drag-handle:active { cursor: grabbing; }
    .model-editor tr { transition: background-color .18s ease, opacity .18s ease; }
    .model-editor tr.dragging { opacity: .5; background: rgba(37, 99, 235, .08); }
    .model-editor tbody.drag-over { outline: 2px dashed rgba(37, 99, 235, .35); outline-offset: -3px; }
    .pill {
      display: inline-flex;
      align-items: center;
      border-radius: 999px;
      padding: 3px 8px;
      font-size: 12px;
      border: 1px solid var(--line);
      background: #fff;
      color: var(--muted);
      white-space: nowrap;
      gap: 6px;
    }
    .pill.ok { color: var(--ok); border-color: rgba(6, 118, 71, .25); background: rgba(6, 118, 71, .08); }
    .pill.bad { color: var(--danger); border-color: rgba(180, 35, 24, .24); background: rgba(180, 35, 24, .08); }
    .pill.warn { color: #b45309; border-color: rgba(180, 83, 9, .28); background: rgba(180, 83, 9, .08); }
    .pill.run { color: #1d4ed8; border-color: rgba(37, 99, 235, .28); background: rgba(37, 99, 235, .08); }
    .pill.run .live-dot {
      width: 7px;
      height: 7px;
      background: #2563eb;
      box-shadow: 0 0 0 0 rgba(37, 99, 235, .55);
      animation: blue-breathe 1.4s ease-in-out infinite;
    }
    .empty {
      padding: 36px 12px;
      text-align: center;
      color: var(--muted);
      border: 1px dashed var(--line);
      border-radius: 8px;
      background: #fbfcfe;
    }
    .log-panel { margin-top: 18px; }
    .log-title {
      display: flex;
      align-items: center;
      gap: 10px;
      flex-wrap: wrap;
      min-width: 0;
    }
    .running-models {
      display: flex;
      align-items: center;
      gap: 6px;
      flex-wrap: wrap;
      min-width: 0;
    }
    .running-model {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      max-width: 240px;
      padding: 3px 8px;
      border: 1px solid rgba(6, 118, 71, .28);
      border-radius: 999px;
      background: rgba(6, 118, 71, .07);
      color: var(--ok);
      font-size: 12px;
      font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    }
    .running-model span:last-child {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .live-dot {
      width: 8px;
      height: 8px;
      border-radius: 999px;
      background: #12b76a;
      box-shadow: 0 0 0 0 rgba(18, 183, 106, .55);
      animation: breathe 1.4s ease-in-out infinite;
      flex: 0 0 auto;
    }
    @keyframes breathe {
      0%, 100% { transform: scale(.82); box-shadow: 0 0 0 0 rgba(18, 183, 106, .45); opacity: .75; }
      50% { transform: scale(1.08); box-shadow: 0 0 0 6px rgba(18, 183, 106, 0); opacity: 1; }
    }
    @keyframes blue-breathe {
      0%, 100% { transform: scale(.82); box-shadow: 0 0 0 0 rgba(37, 99, 235, .45); opacity: .75; }
      50% { transform: scale(1.08); box-shadow: 0 0 0 6px rgba(37, 99, 235, 0); opacity: 1; }
    }
    .log-table-wrap {
      max-height: 340px;
      overflow: auto;
    }
    .log-table { font-size: 12px; }
    .log-table th {
      position: sticky;
      top: 0;
      z-index: 1;
    }
    .log-table th, .log-table td {
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .log-time-col { width: 154px; }
    .log-status-col { width: 112px; }
    .log-model-col { width: 30ch; }
    .log-attempt-col { width: 72px; }
    .log-seconds-col { width: 80px; }
    .log-error-col { width: auto; }
    .log-action-col { width: 74px; }
    .log-empty {
      padding: 22px 12px;
      text-align: center;
      color: var(--muted);
      border: 1px dashed var(--line);
      border-radius: 8px;
      background: #fbfcfe;
      font-size: 13px;
    }
    .log-entry.ok { background: rgba(6, 118, 71, .045); }
    .log-entry.bad { background: rgba(180, 35, 24, .045); }
    .log-entry.warn { background: rgba(180, 83, 9, .06); }
    .log-status { font-weight: 700; }
    .log-model { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; color: var(--text); }
    .log-error { color: var(--danger); }
    .log-error.warn, .log-status.warn { color: #b45309; }
    .log-action { overflow: visible; }
    .log-retry { min-height: 22px; padding: 2px 8px; font-size: 11px; }
    .log-time { color: var(--muted); white-space: nowrap; }
    @media (max-width: 860px) {
      .app { padding: 16px; }
      .top { display: grid; }
      .status { text-align: left; min-width: 0; }
      .grid { grid-template-columns: 1fr; }
      .toolbar { align-items: stretch; }
      .toolbar .actions { width: 100%; }
      .toolbar .actions button { flex: 1; }
      th.progress, td.progress, th.result-time, td.result-time { display: none; }
      .drag { width: 42px; }
      .row-actions { width: 108px; }
    }
  </style>
</head>
<body>
  <main class="app">
    <section class="top">
      <div class="brand">
        <h1>API Alive</h1>
        <p>VPS CLI model liveness dashboard</p>
      </div>
      <div class="status">
        <div><strong id="configPath">config.json</strong></div>
        <div id="message">Loading...</div>
      </div>
    </section>

    <section class="grid">
      <aside class="panel">
        <header>
          <h2>Runtime</h2>
          <div class="header-actions">
            <button class="secondary" id="reloadBtn">Refresh</button>
            <button id="saveConfigBtn">Save runtime</button>
          </div>
        </header>
        <div class="body settings">
          <label>Base URL
            <input id="baseURL" placeholder="https://cpa.example.com">
          </label>
          <label>Listen address
            <input id="listenAddr" placeholder="0.0.0.0:8080">
          </label>
          <label>Timeout seconds
            <input id="timeoutSeconds" type="number" min="1" step="1">
          </label>
          <label>Per-model min interval (seconds)
            <input id="batchMinIntervalSeconds" type="number" min="0" step="1">
          </label>
          <label>Max output chars
            <input id="maxOutputChars" type="number" min="1" step="1">
          </label>
          <label>Access token
            <input id="accessToken" type="text" autocomplete="off" spellcheck="false">
          </label>
        </div>
      </aside>

      <section class="panel">
        <header>
          <h2>Models</h2>
          <div class="header-actions models-actions">
            <span class="pill selection-count" id="selectedCount">0/0</span>
            <form class="add-form" id="addForm" hidden>
              <input id="newModel" placeholder="gpt-5 or vendor/gpt-5.5">
              <select id="newModelGroup" title="Target group"></select>
              <button type="submit">Add</button>
            </form>
            <button class="secondary" id="addGroupBtn" type="button" hidden>Add group</button>
            <button class="secondary" id="editModelsBtn" type="button">Edit</button>
            <button class="secondary" id="cancelEditBtn" type="button" hidden>Cancel</button>
            <button id="runSelectedBtn">Run selected</button>
            <button class="secondary" id="clearResultsBtn" type="button">Clear results</button>
            <button class="secondary" id="stopAllBtn" type="button">Stop all</button>
          </div>
        </header>
        <div class="body">
          <div id="modelHost"></div>
        </div>
      </section>
    </section>

    <section class="panel log-panel">
      <header>
        <div class="log-title">
          <h2>Log</h2>
        </div>
        <div class="header-actions">
          <button class="alert-button alert-request" id="notificationBtn" type="button">Allow alerts</button>
        </div>
      </header>
      <div class="body">
        <div class="log-table-wrap">
          <table class="log-table">
            <colgroup>
              <col class="log-time-col">
              <col class="log-status-col">
              <col class="log-model-col">
              <col class="log-attempt-col">
              <col class="log-seconds-col">
              <col class="log-error-col">
              <col class="log-action-col">
            </colgroup>
            <thead><tr><th>Time</th><th>Status</th><th>Model</th><th>Try</th><th>Seconds</th><th>Error</th><th class="log-action"></th></tr></thead>
            <tbody id="logList"></tbody>
          </table>
        </div>
      </div>
    </section>
  </main>

  <script>
    const state = { config: null, task: {}, lastServerTask: {}, selected: new Set(), results: new Map(), running: false, runningModels: new Set(), logEntries: [], editing: false, draftGroups: [], draftModels: [], draftModelLoopCounts: {}, nextDraftGroupID: 1, dirtyLoopCounts: new Set(), editLockedModels: new Set(), collapsedGroups: new Set(), viewCollapsedBeforeEdit: new Set(), groupsCollapsedInitialized: false, dragModel: '', dragGroupID: '', dragExpandTimer: null, dragExpandGroupID: '', optimisticStarts: new Map(), optimisticStops: new Map(), localStopLogs: new Map(), optimisticClearedResults: new Map(), nextLocalActionID: 1, lastServerRevision: 0, serverInstanceID: '', pendingRestartNotice: false, successNotificationsPrimed: false, notifiedSuccessLogKeys: new Set(), failureFaviconPrimed: false, backgroundSuccessFavicon: false, backgroundFailedFavicon: false, handledFailureFaviconKey: '', faviconStatus: '', modelTableMode: '', modelRowOrder: [] };
    const maxLogEntries = 100;
    const idlePollMS = 60000;
    const runningPollMS = 5000;
    const offlinePollMS = 5000;
    const localTrustWindowMS = 12000;
    const readTimeoutMS = 10000;
    const writeTimeoutMS = 20000;
    const streamRetryInitialMS = 1000;
    const streamRetryMaxMS = 30000;
    let pollTimer = null;
    let taskEventSource = null;
    let streamRetryTimer = null;
    let streamRetryDelayMS = streamRetryInitialMS;
    const faviconColors = {
      idle: { fill: '#94a3b8', highlight: '#cbd5e1' },
      running: { fill: '#2563eb', highlight: '#93c5fd' },
      success: { fill: '#22c55e', highlight: '#86efac' },
      failed: { fill: '#ef4444', highlight: '#fca5a5' },
    };
    const faviconCache = {};
    const $ = (id) => document.getElementById(id);

    function setMessage(text) { $('message').textContent = text; }
    function accessToken() {
      const queryToken = new URLSearchParams(window.location.search).get('token');
      if (queryToken) {
        try { sessionStorage.setItem('apiAliveToken', queryToken); } catch (err) { /* storage may be unavailable */ }
        return queryToken;
      }
      try { return sessionStorage.getItem('apiAliveToken') || ''; } catch (err) { return ''; }
    }
    function setAccessToken(token) {
      token = String(token || '').trim();
      if (!token) return;
      try { sessionStorage.setItem('apiAliveToken', token); } catch (err) { /* storage may be unavailable */ }
      const url = new URL(window.location.href);
      url.searchParams.set('token', token);
      window.history.replaceState(null, '', url.toString());
      closeTaskStream();
    }
    function resultFor(model) { return state.results.get(model) || null; }
    function escapeText(value) {
      return String(value ?? '').replace(/[&<>"']/g, c => ({ '&':'&amp;', '<':'&lt;', '>':'&gt;', '"':'&quot;', "'":'&#39;' }[c]));
    }
    function twoDigits(value) { return String(value).padStart(2, '0'); }
    function displayDateTime(value) {
      if (!value) return '';
      const date = new Date(value);
      if (Number.isNaN(date.getTime())) return value;
      return date.getFullYear() + '-' + twoDigits(date.getMonth() + 1) + '-' + twoDigits(date.getDate()) + ' ' +
        twoDigits(date.getHours()) + ':' + twoDigits(date.getMinutes()) + ':' + twoDigits(date.getSeconds());
    }
    function visibleModels() { return state.editing ? state.draftModels : flattenGroups(visibleGroups()); }
    function visibleGroups() { return state.editing ? state.draftGroups : configGroups(state.config); }
    function defaultGroupName() { return 'Default'; }
    function providerValue(value) {
      return String(value || 'codex').toLowerCase() === 'claude' ? 'claude' : 'codex';
    }
    function providerLabel(value) {
      return providerValue(value) === 'claude' ? 'Claude' : 'Codex';
    }
    function providerIconHTML(value) {
      if (providerValue(value) === 'claude') {
        return '<span class="provider-icon" data-provider-icon="claude" title="Claude" aria-label="Claude"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100" class="w-full fill-current" role="img" aria-hidden="true"><path d="m19.6 66.5 19.7-11 .3-1-.3-.5h-1l-3.3-.2-11.2-.3L14 53l-9.5-.5-2.4-.5L0 49l.2-1.5 2-1.3 2.9.2 6.3.5 9.5.6 6.9.4L38 49.1h1.6l.2-.7-.5-.4-.4-.4L29 41l-10.6-7-5.6-4.1-3-2-1.5-2-.6-4.2 2.7-3 3.7.3.9.2 3.7 2.9 8 6.1L37 36l1.5 1.2.6-.4.1-.3-.7-1.1L33 25l-6-10.4-2.7-4.3-.7-2.6c-.3-1-.4-2-.4-3l3-4.2L28 0l4.2.6L33.8 2l2.6 6 4.1 9.3L47 29.9l2 3.8 1 3.4.3 1h.7v-.5l.5-7.2 1-8.7 1-11.2.3-3.2 1.6-3.8 3-2L61 2.6l2 2.9-.3 1.8-1.1 7.7L59 27.1l-1.5 8.2h.9l1-1.1 4.1-5.4 6.9-8.6 3-3.5L77 13l2.3-1.8h4.3l3.1 4.7-1.4 4.9-4.4 5.6-3.7 4.7-5.3 7.1-3.2 5.7.3.4h.7l12-2.6 6.4-1.1 7.6-1.3 3.5 1.6.4 1.6-1.4 3.4-8.2 2-9.6 2-14.3 3.3-.2.1.2.3 6.4.6 2.8.2h6.8l12.6 1 3.3 2 1.9 2.7-.3 2-5.1 2.6-6.8-1.6-16-3.8-5.4-1.3h-.8v.4l4.6 4.5 8.3 7.5L89 80.1l.5 2.4-1.3 2-1.4-.2-9.2-7-3.6-3-8-6.8h-.5v.7l1.8 2.7 9.8 14.7.5 4.5-.7 1.4-2.6 1-2.7-.6-5.8-8-6-9-4.7-8.2-.5.4-2.9 30.2-1.3 1.5-3 1.2-2.5-2-1.4-3 1.4-6.2 1.6-8 1.3-6.4 1.2-7.9.7-2.6v-.2H49L43 72l-9 12.3-7.2 7.6-1.7.7-3-1.5.3-2.8L24 86l10-12.8 6-7.9 4-4.6-.1-.5h-.3L17.2 77.4l-4.7.6-2-2 .2-3 1-1 8-5.5Z"></path></svg></span>';
      }
      return '<span class="provider-icon" data-provider-icon="codex" title="Codex" aria-label="Codex"><svg viewBox="0 0 24 24" role="img" aria-hidden="true"><path d="M22.2819 9.8211a5.9847 5.9847 0 0 0-.5157-4.9108 6.0462 6.0462 0 0 0-6.5098-2.9A6.0651 6.0651 0 0 0 4.9807 4.1818a5.9847 5.9847 0 0 0-3.9977 2.9 6.0462 6.0462 0 0 0 .7427 7.0966 5.98 5.98 0 0 0 .511 4.9107 6.051 6.051 0 0 0 6.5146 2.9001A5.9847 5.9847 0 0 0 13.2599 24a6.0557 6.0557 0 0 0 5.7718-4.2058 5.9894 5.9894 0 0 0 3.9977-2.9001 6.0557 6.0557 0 0 0-.7475-7.0729zm-9.022 12.6081a4.4755 4.4755 0 0 1-2.8764-1.0408l.1419-.0804 4.7783-2.7582a.7948.7948 0 0 0 .3927-.6813v-6.7369l2.02 1.1686a.071.071 0 0 1 .038.052v5.5826a4.504 4.504 0 0 1-4.4945 4.4944zm-9.6607-4.1254a4.4708 4.4708 0 0 1-.5346-3.0137l.142.0852 4.783 2.7582a.7712.7712 0 0 0 .7806 0l5.8428-3.3685v2.3324a.0804.0804 0 0 1-.0332.0615L9.74 19.9502a4.4992 4.4992 0 0 1-6.1408-1.6464zM2.3408 7.8956a4.485 4.485 0 0 1 2.3655-1.9728V11.6a.7664.7664 0 0 0 .3879.6765l5.8144 3.3543-2.0201 1.1685a.0757.0757 0 0 1-.071 0l-4.8303-2.7865A4.504 4.504 0 0 1 2.3408 7.872zm16.5963 3.8558L13.1038 8.364 15.1192 7.2a.0757.0757 0 0 1 .071 0l4.8303 2.7913a4.4944 4.4944 0 0 1-.6765 8.1042v-5.6772a.79.79 0 0 0-.407-.667zm2.0107-3.0231l-.142-.0852-4.7735-2.7818a.7759.7759 0 0 0-.7854 0L9.409 9.2297V6.8974a.0662.0662 0 0 1 .0284-.0615l4.8303-2.7866a4.4992 4.4992 0 0 1 6.6802 4.66zM8.3065 12.863l-2.02-1.1638a.0804.0804 0 0 1-.038-.0567V6.0742a4.4992 4.4992 0 0 1 7.3757-3.4537l-.142.0805L8.704 5.459a.7948.7948 0 0 0-.3927.6813zm1.0976-2.3654l2.602-1.4998 2.6069 1.4998v2.9994l-2.5974 1.4997-2.6067-1.4997Z"/></svg></span>';
    }
    function configGroups(config) {
      const groups = (config?.model_groups || []).map(group => ({
        name: String(group.name || defaultGroupName()).trim() || defaultGroupName(),
        provider: providerValue(group.provider),
        models: [...(group.models || [])],
      })).filter(group => group.models.length > 0);
      if (groups.length) return groups;
      const models = [...(config?.models || [])];
      return models.length ? [{ name: defaultGroupName(), provider: providerValue(''), models }] : [];
    }
    function flattenGroups(groups) {
      const seen = new Set();
      const models = [];
      (groups || []).forEach(group => (group.models || []).forEach(model => {
        if (!seen.has(model)) {
          seen.add(model);
          models.push(model);
        }
      }));
      return models;
    }
    function groupKey(index, group) {
      if (group?._id) return 'edit:' + group._id;
      return String(index) + ':' + providerValue(group?.provider) + ':' + (group?.name || defaultGroupName());
    }
    function draftCollapsedGroupsFromView(viewGroups, draftGroups, collapsedGroups) {
      const collapsed = new Set();
      draftGroups.forEach((draftGroup, index) => {
        const viewGroup = viewGroups[index];
        if (viewGroup && collapsedGroups.has(groupKey(index, viewGroup))) collapsed.add(groupKey(index, draftGroup));
      });
      return collapsed;
    }
    function viewCollapsedGroupsFromDraft(draftGroups, viewGroups, collapsedGroups) {
      const collapsed = new Set();
      draftGroups.forEach((draftGroup, index) => {
        const viewGroup = viewGroups[index];
        if (viewGroup && collapsedGroups.has(groupKey(index, draftGroup))) collapsed.add(groupKey(index, viewGroup));
      });
      return collapsed;
    }
    function newDraftGroupID() { return 'group-' + state.nextDraftGroupID++; }
    function ensureDraftGroupIDs() {
      state.draftGroups.forEach(group => {
        if (!group._id) group._id = newDraftGroupID();
      });
    }
    function text(value) { return document.createTextNode(String(value ?? '')); }
    function replaceChildrenWithHTML(element, html) {
      if (element.innerHTML !== html) element.innerHTML = html;
    }
    function faviconHref(status) {
      if (faviconCache[status]) return faviconCache[status];
      const color = faviconColors[status] || faviconColors.idle;
      const svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" width="32" height="32">' +
        '<rect x="0" y="0" width="32" height="32" rx="7" fill="#1e293b"/>' +
        '<circle cx="16" cy="16" r="9" fill="' + color.fill + '"/>' +
        '<circle cx="13.5" cy="13.5" r="3" fill="' + color.highlight + '" opacity="0.8"/>' +
        '</svg>';
      faviconCache[status] = 'data:image/svg+xml,' + encodeURIComponent(svg);
      return faviconCache[status];
    }
    function latestTaskResult(task) {
      const logs = task?.logs || [];
      if (logs.length) return logs[0].result || logs[0];
      return (task?.results || []).filter(res => res.updated_at).sort((a, b) => new Date(b.updated_at) - new Date(a.updated_at))[0] || null;
    }
    function taskFinishedWithFailure(task) {
      if (!task || task.running || !task.finished_at) return false;
      const latest = latestTaskResult(task);
      return !!latest && latest.success === false;
    }
    function failureFaviconKey(task) {
      if (!taskFinishedWithFailure(task)) return '';
      const latest = latestTaskResult(task);
      return [task.id || '', task.finished_at || '', latest.model || '', latest.updated_at || '', latest.attempts || '', latest.duration_ms || '', latest.error || ''].join('|');
    }
    function desiredFaviconStatus() {
      if (isPageForeground()) return state.running ? 'running' : 'idle';
      if (state.backgroundSuccessFavicon) return 'success';
      if (state.running) return 'running';
      if (state.backgroundFailedFavicon) return 'failed';
      return 'idle';
    }
    function updateFavicon() {
      const status = desiredFaviconStatus();
      if (state.faviconStatus === status) return;
      const icon = $('favicon');
      if (icon) icon.href = faviconHref(status);
      state.faviconStatus = status;
    }
    function handlePageAttentionChange() {
      if (isPageForeground()) {
        state.backgroundSuccessFavicon = false;
        state.backgroundFailedFavicon = false;
      }
      updateFavicon();
    }
    function notificationsSupported() { return 'Notification' in window; }
    function notificationPermission() { return notificationsSupported() ? Notification.permission : 'unsupported'; }
    function updateNotificationButton() {
      const btn = $('notificationBtn');
      if (!btn) return;
      const permission = notificationPermission();
      btn.className = 'alert-button';
      if (permission === 'unsupported') {
        btn.classList.add('alert-unavailable');
        btn.textContent = 'No alerts';
        btn.disabled = true;
        btn.title = 'Browser notifications are unavailable in this browser or context.';
      } else if (permission === 'granted') {
        btn.classList.add('alert-on');
        btn.textContent = 'Alerts on';
        btn.disabled = false;
        btn.title = 'Background success notifications are enabled.';
      } else if (permission === 'denied') {
        btn.classList.add('alert-blocked');
        btn.textContent = 'Alerts blocked';
        btn.disabled = false;
        btn.title = 'Notifications are blocked for this site. Use browser site settings to allow them.';
      } else {
        btn.classList.add('alert-request');
        btn.textContent = 'Allow alerts';
        btn.disabled = false;
        btn.title = 'Enable browser notifications for background successes.';
      }
    }
    async function requestNotificationPermission(options = {}) {
      const quiet = !!options.quiet;
      if (!notificationsSupported()) {
        if (!quiet) setMessage('Browser notifications are unavailable.');
        updateNotificationButton();
        return false;
      }
      if (Notification.permission === 'granted') {
        updateNotificationButton();
        return true;
      }
      if (Notification.permission === 'denied') {
        if (!quiet) setMessage('Notifications are blocked. Allow them in browser site settings, then refresh.');
        updateNotificationButton();
        return false;
      }
      const permission = await Notification.requestPermission();
      updateNotificationButton();
      if (!quiet) setMessage(permission === 'granted' ? 'Background alerts enabled.' : 'Background alerts not enabled.');
      return permission === 'granted';
    }
    async function autoRequestNotificationPermission() {
      if (notificationPermission() !== 'default') {
        updateNotificationButton();
        return false;
      }
      return requestNotificationPermission({ quiet: true }).catch(err => {
        console.warn('notification permission request failed', err);
        updateNotificationButton();
        return false;
      });
    }
    function installNotificationPermissionPrompt() {
      autoRequestNotificationPermission();
      const requestAfterGesture = (event) => {
        if (event.target?.closest?.('#notificationBtn')) return;
        if (notificationPermission() === 'default') autoRequestNotificationPermission();
      };
      document.addEventListener('pointerdown', requestAfterGesture, { once: true, capture: true });
      document.addEventListener('keydown', requestAfterGesture, { once: true, capture: true });
    }
    function successLogKey(entry) {
      const res = entry.result || entry;
      return [entry.time || '', res.model || '', res.attempts || '', res.duration_ms || ''].join('|');
    }
    function successfulLogEntries(task) {
      return (task?.logs || []).filter(entry => {
        const res = entry.result || entry;
        return res?.success && res.model;
      });
    }
    function recordSuccessLogEntries(entries) {
      entries.forEach(entry => state.notifiedSuccessLogKeys.add(successLogKey(entry)));
    }
    function isPageForeground() {
      return document.visibilityState === 'visible' && document.hasFocus();
    }
    function notifySuccessEntries(entries) {
      if (!entries.length || isPageForeground() || notificationPermission() !== 'granted') return;
      const newest = entries[0].result || entries[0];
      const models = entries.map(entry => (entry.result || entry).model).filter(Boolean);
      const title = entries.length === 1 ? 'API Alive success' : 'API Alive: ' + entries.length + ' successes';
      const body = entries.length === 1
        ? newest.model + ' succeeded in ' + displaySeconds(newest.duration_ms) + 's'
        : 'New successes: ' + models.join(', ');
      try {
        new Notification(title, {
          body,
          requireInteraction: true,
        });
      } catch (err) {
        console.warn('notification failed', err);
      }
    }
    function handleSuccessNotifications(task) {
      const successes = successfulLogEntries(task);
      if (!state.successNotificationsPrimed) {
        recordSuccessLogEntries(successes);
        state.successNotificationsPrimed = true;
        return;
      }
      const fresh = successes.filter(entry => !state.notifiedSuccessLogKeys.has(successLogKey(entry)));
      recordSuccessLogEntries(fresh);
      if (fresh.length && !isPageForeground()) state.backgroundSuccessFavicon = true;
      notifySuccessEntries(fresh);
    }
    function handleFailureFavicon(task) {
      const key = failureFaviconKey(task);
      if (!state.failureFaviconPrimed) {
        state.handledFailureFaviconKey = key;
        state.failureFaviconPrimed = true;
        return;
      }
      if (!key || key === state.handledFailureFaviconKey) return;
      state.handledFailureFaviconKey = key;
      if (!isPageForeground()) state.backgroundFailedFavicon = true;
    }
    function localTrustExpiresAt() {
      return Date.now() + localTrustWindowMS;
    }
    function isTrustedLocalEntry(entry) {
      return !!entry && Number(entry.expires_at || 0) > Date.now();
    }
    function pruneLocalTrust() {
      state.optimisticStarts.forEach((entry, model) => {
        if (!isTrustedLocalEntry(entry)) state.optimisticStarts.delete(model);
      });
      state.optimisticStops.forEach((entry, model) => {
        if (!isTrustedLocalEntry(entry)) {
          state.optimisticStops.delete(model);
          state.localStopLogs.delete(model);
        }
      });
      state.localStopLogs.forEach((entry, model) => {
        if (!state.optimisticStops.has(model)) state.localStopLogs.delete(model);
      });
      state.optimisticClearedResults.forEach((entry, model) => {
        if (!isTrustedLocalEntry(entry)) state.optimisticClearedResults.delete(model);
      });
    }
    function hasLocalTrust() {
      pruneLocalTrust();
      return state.optimisticStarts.size > 0 || state.optimisticStops.size > 0 || state.optimisticClearedResults.size > 0;
    }
    function resultStateKey(res) {
      if (!res) return '';
      return [res.model || '', res.updated_at || '', res.attempts || '', res.success ? '1' : '0', res.duration_ms || '', res.error || ''].join('|');
    }
    function taskResultFor(task, model) {
      return (task?.results || []).find(res => res.model === model) || null;
    }
    function resyncState() {
      return pollState().catch(err => setMessage(err.message));
    }
    function schedulePoll() {
      clearTimeout(pollTimer);
      const delay = state.running || hasLocalTrust() ? runningPollMS : (taskEventSource ? idlePollMS : offlinePollMS);
      pollTimer = setTimeout(resyncState, delay);
    }
    function scheduleStreamReconnect() {
      if (streamRetryTimer || !state.config) return;
      const delay = streamRetryDelayMS;
      streamRetryDelayMS = Math.min(streamRetryDelayMS * 2, streamRetryMaxMS);
      streamRetryTimer = setTimeout(() => {
        streamRetryTimer = null;
        connectTaskStream();
      }, delay);
    }
    function connectTaskStream() {
      if (taskEventSource || !state.config || !('EventSource' in window)) return;
      clearTimeout(streamRetryTimer);
      streamRetryTimer = null;
      const source = new EventSource('/api/events?token=' + encodeURIComponent(accessToken()));
      taskEventSource = source;
      source.onmessage = event => {
        if (!event.data) return;
        try {
          acceptServerTask(JSON.parse(event.data) || {});
        } catch (err) {
          console.warn('task stream parse failed', err);
        }
      };
      source.onopen = () => {
        if (taskEventSource !== source) return;
        streamRetryDelayMS = streamRetryInitialMS;
        resyncState();
      };
      source.onerror = () => {
        if (taskEventSource !== source) return;
        if (source.readyState !== EventSource.CLOSED) return;
        taskEventSource = null;
        source.close();
        scheduleStreamReconnect();
      };
    }
    function closeTaskStream() {
      clearTimeout(streamRetryTimer);
      streamRetryTimer = null;
      if (!taskEventSource) return;
      taskEventSource.close();
      taskEventSource = null;
    }
    function setBusy(value) {
      state.running = value;
      updateModelHeaderControls();
      document.querySelectorAll('[data-run-one]').forEach(btn => btn.disabled = state.editing);
      document.querySelectorAll('[data-stop-one]').forEach(btn => btn.disabled = state.editing || !state.runningModels.has(btn.dataset.stopOne));
      renderRunningModels();
    }
    function renderRunningModels() {
      const host = $('runningModels');
      if (!host) return;
      const models = [...state.runningModels];
      host.innerHTML = models.map(model => '<span class="running-model" title="' + escapeText(model) + '"><span class="live-dot"></span><span>' + escapeText(model) + '</span></span>').join('');
    }
    function isWarningResult(res) {
      return res?.success === false && res?.warning === true;
    }
    function logDetailTitle(res) {
      const lines = [
        'Prompt: ' + (res.prompt || '(none)'),
        'Expected: ' + (res.expected || '(none)'),
        'Response: ' + (res.output || '(empty response)'),
      ];
      if (res.success === false) lines.push('Error: ' + (res.error || 'unknown error'));
      return lines.join('\n');
    }
    function canRetryLogEntry(entry, latest) {
      const res = entry?.result || entry;
      if (!isWarningResult(res) || !res.model) return false;
      if (state.editing || state.runningModels.has(res.model)) return false;
      if (latest.get(res.model) !== entry) return false;
      return (state.config?.models || []).includes(res.model);
    }
    function renderLog() {
      const host = $('logList');
      if (!state.logEntries.length) {
        host.innerHTML = '<tr><td class="log-empty" colspan="7">Ready.</td></tr>';
        return;
      }
      const latest = new Map();
      state.logEntries.forEach(entry => {
        const model = (entry.result || entry)?.model;
        if (model && !latest.has(model)) latest.set(model, entry);
      });
      host.innerHTML = state.logEntries.map(entry => {
        const res = entry.result || entry;
        const warning = isWarningResult(res);
        const status = res.success ? 'success' : (isCanceledResult(res) ? 'canceled' : (warning ? 'warning' : 'failed'));
        const cls = res.success ? 'ok' : (warning ? 'warn' : 'bad');
        const icon = res.success ? '✅' : (warning ? '⚠️' : '❌');
        const seconds = Math.round((res.duration_ms || 0) / 1000);
        const time = displayDateTime(entry.time);
        const errorText = res.success ? '' : (res.error || 'unknown error');
        const detailText = warning ? logDetailTitle(res) : errorText;
        const detail = warning ? ' title="' + escapeText(detailText) + '"' : '';
        const retry = canRetryLogEntry(entry, latest)
          ? '<button type="button" class="secondary log-retry" data-retry-log="' + escapeText(res.model) + '" title="Retry this model once">Retry</button>'
          : '';
        return '<tr class="log-entry ' + cls + '"' + detail + '>' +
          '<td class="log-time">' + escapeText(time) + '</td>' +
          '<td class="log-status' + (warning ? ' warn' : '') + '">' + icon + ' ' + status + '</td>' +
          '<td class="log-model">' + escapeText(res.model) + '</td>' +
          '<td>' + escapeText(displayAttemptProgress(entry)) + '</td>' +
          '<td>' + escapeText(seconds) + '</td>' +
          '<td class="log-error' + (warning ? ' warn' : '') + '" title="' + escapeText(detailText) + '">' + escapeText(errorText) + '</td>' +
          '<td class="log-action">' + retry + '</td></tr>';
      }).join('');
    }
    function updateSelectedCount() {
      const models = visibleModels();
      $('selectedCount').textContent = state.editing ? 'Editing' : state.selected.size + '/' + models.length;
      updateModelHeaderControls();
      document.querySelectorAll('[data-select-group]').forEach(selectAll => {
        const group = visibleGroups()[Number(selectAll.dataset.selectGroup)];
        const groupModels = group?.models || [];
        const selectedCount = groupModels.filter(model => state.selected.has(model)).length;
        selectAll.checked = groupModels.length > 0 && selectedCount === groupModels.length;
        selectAll.indeterminate = selectedCount > 0 && selectedCount < groupModels.length;
        const groupCount = selectAll.closest('[data-view-group]')?.querySelector('.group-count');
        if (groupCount) groupCount.textContent = groupSelectionLabel(group);
      });
    }
    function updateModelHeaderControls() {
      $('runSelectedBtn').disabled = state.editing || runnableSelectedModels().length === 0;
      $('runSelectedBtn').hidden = state.editing;
      $('clearResultsBtn').disabled = state.editing || !hasClearableResults();
      $('clearResultsBtn').hidden = state.editing;
      $('stopAllBtn').disabled = state.editing || stoppableModels().length === 0;
      $('stopAllBtn').hidden = state.editing;
      $('addForm').hidden = !state.editing;
      $('addGroupBtn').hidden = !state.editing;
      $('cancelEditBtn').hidden = !state.editing;
      $('cancelEditBtn').disabled = false;
      $('editModelsBtn').disabled = !state.config;
      $('editModelsBtn').textContent = state.editing ? 'Save' : 'Edit';
      $('editModelsBtn').className = state.editing ? '' : 'secondary';
    }
    function runnableSelectedModels() {
      return [...state.selected].filter(model => model);
    }
    function hasClearableResults() {
      return [...state.results.values()].some(res => res?.model && !state.runningModels.has(res.model));
    }
    function stoppableModels() {
      return orderedModelNames([...state.runningModels]).filter(model => state.runningModels.has(model));
    }
    function terminalResultAvailable(model, res) {
      if (!res?.updated_at) return false;
      if (res.success || isCanceledResult(res)) return true;
      const loopCount = activeLoopCountFor(model);
      return loopCount > 0 && displayAttemptNumber(res.attempts) >= loopCount;
    }
    function statusPill(model) {
      const res = resultFor(model);
      if (state.runningModels.has(model) && !terminalResultAvailable(model, res)) return '<span class="pill run"><span class="live-dot"></span>Running</span>';
      if (!res) return '<span class="pill">Idle</span>';
      if (res.success) return '<span class="pill ok">Success (' + escapeText(displaySeconds(res.duration_ms)) + 's)</span>';
      if (isWarningResult(res)) return '<span class="pill warn">Warning</span>';
      return '<span class="pill bad">' + (isCanceledResult(res) ? 'Canceled' : 'Failed') + '</span>';
    }
    function isCanceledResult(res) {
      return res?.success === false && res.error === 'context canceled';
    }
    function activeLoopCountFor(model) {
      const counts = state.task?.loop_counts || {};
      return normalizeLoopCount(Object.prototype.hasOwnProperty.call(counts, model) ? counts[model] : loopCountFor(model));
    }
    function displayProgress(model, res) {
      if (!res) return '';
      return displayAttemptNumber(res.attempts || 1) + '/' + loopCountLabel(activeLoopCountFor(model));
    }
    function displayAttemptProgress(entry) {
      const res = entry.result || entry;
      if (!res?.attempts) return '';
      return displayAttemptNumber(res.attempts) + '/' + loopCountLabel(entry.loop_count ?? activeLoopCountFor(res.model));
    }
    function displaySeconds(durationMS) {
      return Math.round((durationMS || 0) / 1000);
    }
    function displayAttemptNumber(value) {
      const count = Number(value) || 1;
      return Math.max(1, Math.floor(count));
    }
    function normalizeLoopCount(value) {
      const digits = String(value ?? '').replace(/\D/g, '').slice(0, 2);
      if (digits === '') return 1;
      return Math.max(0, Math.min(99, Number(digits)));
    }
    const loopCountChoices = [0, 1, 5, 10, 20, 30, 40, 50, 60, 70, 80, 90, 99];
    function normalizeLoopCountChoice(value) {
      const count = normalizeLoopCount(value);
      let best = loopCountChoices[0];
      loopCountChoices.forEach(choice => {
        const bestDistance = Math.abs(best - count);
        const choiceDistance = Math.abs(choice - count);
        if (choiceDistance < bestDistance || (choiceDistance === bestDistance && choice > best)) best = choice;
      });
      return best;
    }
    function loopCountValue(value) {
      return String(normalizeLoopCountChoice(value));
    }
    function loopCountLabel(count) {
      return normalizeLoopCount(count) === 0 ? '∞' : String(normalizeLoopCount(count));
    }
    function modelLoopCounts() { return state.config?.model_loop_counts || {}; }
    function loopCountFor(model) {
      const counts = modelLoopCounts();
      return normalizeLoopCountChoice(Object.prototype.hasOwnProperty.call(counts, model) ? counts[model] : 1);
    }
    function draftLoopCountFor(model) {
      return normalizeLoopCountChoice(Object.prototype.hasOwnProperty.call(state.draftModelLoopCounts, model) ? state.draftModelLoopCounts[model] : 1);
    }
    function mergeDirtyLoopCounts(config) {
      if (!config) return config;
      const merged = { ...config, models: [...(config.models || [])], model_loop_counts: { ...(config.model_loop_counts || {}) } };
      const currentCounts = state.config?.model_loop_counts || {};
      const models = new Set(merged.models || []);
      state.dirtyLoopCounts.forEach(model => {
        if (!models.has(model)) {
          state.dirtyLoopCounts.delete(model);
          return;
        }
        if (currentCounts[model] !== undefined) {
          merged.model_loop_counts[model] = normalizeLoopCountChoice(currentCounts[model]);
        }
      });
      return merged;
    }
    function clearDirtyLoopCounts(models) {
      if (!models) {
        state.dirtyLoopCounts.clear();
        return;
      }
      models.forEach(model => state.dirtyLoopCounts.delete(model));
    }
    function loopCountsForModels(models, source) {
      const out = {};
      models.forEach(model => {
        out[model] = normalizeLoopCountChoice(Object.prototype.hasOwnProperty.call(source || {}, model) ? source[model] : 1);
      });
      return out;
    }
    function loopCountOptions(value) {
      const selected = normalizeLoopCountChoice(value);
      let html = '';
      loopCountChoices.forEach(count => {
        html += '<option value="' + count + '"' + (count === selected ? ' selected' : '') + '>' + count + '</option>';
      });
      return html;
    }
    function loopCountControl(model, value, draft) {
      const attr = draft ? 'data-draft-attempt-limit' : 'data-attempt-limit';
      return '<span class="attempt-limit-control"><select class="attempt-limit-select" autocomplete="off" data-keepassxc-ignore="true" data-lpignore="true" data-1p-ignore="true" data-bwignore="true" data-form-type="other" ' + attr + '="' + escapeText(model) + '" title="0 means unlimited">' + loopCountOptions(value) + '</select></span>';
    }
    function modelTableNeedsReset(mode) {
      return state.modelTableMode !== mode;
    }
    function rememberModelTable(mode, models = []) {
      state.modelTableMode = mode;
      state.modelRowOrder = [...models];
    }
    function resetModelTableState() {
      state.modelTableMode = '';
      state.modelRowOrder = [];
    }
    function modelRow(model) {
      return [...document.querySelectorAll('[data-model-row]')].find(row => row.dataset.modelRow === model) || null;
    }
    function captureModelRects() {
      const first = new Map();
      document.querySelectorAll('[data-model-row]').forEach(row => {
        first.set('model:' + row.dataset.modelRow, row.getBoundingClientRect());
      });
      document.querySelectorAll('[data-edit-group-id]').forEach(section => {
        first.set('group:' + section.dataset.editGroupId, section.getBoundingClientRect());
      });
      return first;
    }
    function placeChildAt(parent, child, index) {
      const current = parent.children[index] || null;
      if (current !== child) parent.insertBefore(child, current);
    }
    function animateModelRows(first) {
      requestAnimationFrame(() => {
        document.querySelectorAll('[data-model-row], [data-edit-group-id]').forEach(row => {
          if (row.dataset.modelRow === state.dragModel || row.dataset.editGroupId === state.dragGroupID) return;
          const key = row.dataset.modelRow ? 'model:' + row.dataset.modelRow : 'group:' + row.dataset.editGroupId;
          const before = first.get(key);
          if (!before) return;
          if (row._sortAnimation) {
            row._sortAnimation.cancel();
            row._sortAnimation = null;
          }
          const after = row.getBoundingClientRect();
          const dx = before.left - after.left;
          const dy = before.top - after.top;
          if (!dx && !dy) return;
          if (typeof row.animate !== 'function' || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
          const animation = row.animate([
            { transform: 'translate(' + dx + 'px, ' + dy + 'px)' },
            { transform: 'translate(0, 0)' },
          ], { duration: 180, easing: 'ease' });
          row._sortAnimation = animation;
          const clearAnimation = () => {
            if (row._sortAnimation === animation) row._sortAnimation = null;
          };
          animation.onfinish = clearAnimation;
          animation.oncancel = clearAnimation;
        });
      });
    }
    function renderModelsAnimated() {
      const first = captureModelRects();
      renderModels();
      animateModelRows(first);
    }
    function updateAddGroupSelect() {
      const select = $('newModelGroup');
      if (!select) return;
      const current = select.value;
      ensureDraftGroupIDs();
      select.innerHTML = state.draftGroups.map(group => '<option value="' + escapeText(group._id) + '">' + escapeText((group.name || defaultGroupName()) + ' · ' + providerLabel(group.provider)) + '</option>').join('');
      if (state.draftGroups.some(group => group._id === current)) select.value = current;
      else if (state.draftGroups.length) select.value = state.draftGroups[state.draftGroups.length - 1]._id;
    }
    function setGroupBodyCollapsed(body, collapsed) {
      const initialized = body.dataset.collapseInitialized === 'true';
      const wasCollapsed = body.dataset.collapsed === 'true';
      body.dataset.collapsed = String(collapsed);
      body.setAttribute('aria-hidden', String(collapsed));

      if (!initialized) {
        body.dataset.collapseInitialized = 'true';
        body.classList.toggle('collapsed', collapsed);
        body.style.height = collapsed ? '0px' : '';
        return;
      }
      if (wasCollapsed === collapsed) {
        body.classList.toggle('collapsed', collapsed);
        if (!body.classList.contains('animating')) body.style.height = collapsed ? '0px' : '';
        return;
      }

      if (body._collapseFinish) body.removeEventListener('transitionend', body._collapseFinish);
      const startHeight = body.getBoundingClientRect().height;
      body.classList.add('animating');
      body.style.height = startHeight + 'px';
      body.offsetHeight;
      body.classList.toggle('collapsed', collapsed);
      const targetHeight = collapsed ? 0 : body.scrollHeight;
      body.style.height = targetHeight + 'px';

      body._collapseFinish = event => {
        if (event.target !== body || event.propertyName !== 'height') return;
        body.classList.remove('animating');
        body.style.height = collapsed ? '0px' : '';
        body.removeEventListener('transitionend', body._collapseFinish);
        body._collapseFinish = null;
      };
      body.addEventListener('transitionend', body._collapseFinish);
    }
    function renderModelEditor(models) {
      const groups = visibleGroups();
      ensureDraftGroupIDs();
      updateAddGroupSelect();
      if (!groups.length) {
        $('modelHost').innerHTML = '<div class="empty">No models configured.</div>';
        resetModelTableState();
        return;
      }
      if (modelTableNeedsReset('edit')) {
        $('modelHost').innerHTML = '<div class="model-groups model-editor" id="modelGroups"></div>';
        rememberModelTable('edit', models);
      }
      const host = $('modelGroups');
      installModelEditorDragSurface(host);
      const keep = new Set(groups.map(group => group._id));
      [...host.querySelectorAll('[data-edit-group-id]')].forEach(section => {
        if (!keep.has(section.dataset.editGroupId)) section.remove();
      });
      groups.forEach((group, groupIndex) => {
        let section = host.querySelector('[data-edit-group-id="' + group._id + '"]');
        if (!section) {
          section = createModelEditorGroup(group);
        }
        placeChildAt(host, section, groupIndex);
        updateModelEditorGroup(section, group, groupIndex);
        const tbody = section.querySelector('tbody');
        group.models.forEach((model, modelIndex) => {
          let row = modelRow(model);
          if (!row) row = createModelEditorRow(model);
          placeChildAt(tbody, row, modelIndex);
          updateModelEditorRow(model);
        });
        [...tbody.querySelectorAll('[data-model-row]')].forEach(row => {
          if (!group.models.includes(row.dataset.modelRow)) row.remove();
        });
      });
      models.forEach(updateModelEditorRow);
    }
    function createModelEditorGroup(group) {
      const section = document.createElement('section');
      section.className = 'model-group';
      section.dataset.editGroupId = group._id;
      section.innerHTML = '<div class="model-group-header">' +
        '<span class="group-drag-handle" draggable="true" data-group-drag-handle title="Drag group">≡</span>' +
        '<button type="button" class="group-toggle" data-toggle-group="0">▾</button>' +
        '<input class="group-name-input" data-group-name="0" maxlength="32">' +
        '<select class="group-provider-select" data-group-provider="0"><option value="codex">Codex</option><option value="claude">Claude</option></select>' +
        '<span class="group-count"></span>' +
        '</div><div class="model-group-body"><div class="model-group-body-inner"><table class="model-table model-editor"><thead><tr>' +
        '<th class="drag"></th><th class="model-heading">Model</th><th class="attempt-limit">Retries</th><th class="editor-actions">Actions</th>' +
        '</tr></thead><tbody data-drop-group="0"></tbody></table></div></div>';
      section.querySelector('[data-toggle-group]').addEventListener('click', event => toggleGroupCollapsed(Number(event.currentTarget.dataset.toggleGroup || 0)));
      const nameInput = section.querySelector('[data-group-name]');
      nameInput.addEventListener('input', () => {
        const groupIndex = Number(nameInput.dataset.groupName || 0);
        const group = state.draftGroups[groupIndex];
        if (!group) return;
        group.name = nameInput.value.trim() || defaultGroupName();
        updateAddGroupSelect();
      });
      const providerSelect = section.querySelector('[data-group-provider]');
      providerSelect.addEventListener('change', () => {
        const groupIndex = Number(providerSelect.dataset.groupProvider || 0);
        const group = state.draftGroups[groupIndex];
        if (!group) return;
        group.provider = providerValue(providerSelect.value);
        updateAddGroupSelect();
        renderModels();
      });
      const tbody = section.querySelector('[data-drop-group]');
      installDropTarget(tbody);
      installGroupDropTarget(section);
      installGroupDrag(section);
      return section;
    }
    function updateModelEditorGroup(section, group, groupIndex) {
      section.dataset.editGroup = String(groupIndex);
      section.dataset.editGroupId = group._id;
      const key = groupKey(groupIndex, group);
      const collapsed = state.collapsedGroups.has(key);
      const header = section.querySelector('.model-group-header');
      header.classList.toggle('collapsed', collapsed);
      const toggle = section.querySelector('[data-toggle-group]');
      toggle.dataset.toggleGroup = String(groupIndex);
      toggle.textContent = collapsed ? '▸' : '▾';
      const input = section.querySelector('[data-group-name]');
      input.dataset.groupName = String(groupIndex);
      if (document.activeElement !== input && input.value !== (group.name || defaultGroupName())) input.value = group.name || defaultGroupName();
      const providerSelect = section.querySelector('[data-group-provider]');
      providerSelect.dataset.groupProvider = String(groupIndex);
      if (document.activeElement !== providerSelect && providerSelect.value !== providerValue(group.provider)) providerSelect.value = providerValue(group.provider);
      section.querySelector('.group-count').textContent = group.models.length + ' model(s)';
      const body = section.querySelector('.model-group-body');
      setGroupBodyCollapsed(body, collapsed);
      const tbody = section.querySelector('[data-drop-group]');
      tbody.dataset.dropGroup = String(groupIndex);
      section.classList.toggle('group-dragging', state.dragGroupID === group._id);
    }
    function createModelEditorRow(model) {
      const row = document.createElement('tr');
      row.dataset.modelRow = model;
      row.draggable = true;

      const dragCell = document.createElement('td');
      dragCell.className = 'drag';
      dragCell.innerHTML = '<span class="drag-handle" title="Drag to reorder">≡</span>';

      const modelCell = document.createElement('td');
      modelCell.className = 'model';
      modelCell.title = model;
      modelCell.appendChild(text(model));

      const retryCell = document.createElement('td');
      retryCell.className = 'attempt-limit';
      retryCell.setAttribute('data-keepassxc-ignore', 'true');
      retryCell.innerHTML = loopCountControl(model, draftLoopCountFor(model), true);
      const retryControl = retryCell.querySelector('[data-draft-attempt-limit]');
      retryControl.addEventListener('change', () => {
        state.draftModelLoopCounts[model] = normalizeLoopCountChoice(retryControl.value);
      });

      const actionCell = document.createElement('td');
      actionCell.className = 'editor-actions';
      actionCell.innerHTML = '<button type="button" class="secondary table-action" data-delete-model="' + escapeText(model) + '">Delete</button>';
      actionCell.querySelector('[data-delete-model]').addEventListener('click', () => deleteModel(model));

      row.addEventListener('dragstart', event => {
        state.dragModel = model;
        row.classList.add('dragging');
        event.dataTransfer.effectAllowed = 'move';
        event.dataTransfer.setData('text/plain', model);
      });
      row.addEventListener('dragend', cleanupDragState);

      row.append(dragCell, modelCell, retryCell, actionCell);
      return row;
    }
    function updateModelEditorRow(model) {
      const row = modelRow(model);
      if (!row) return;
      const retryControl = row.querySelector('[data-draft-attempt-limit]');
      if (document.activeElement !== retryControl && retryControl.value !== loopCountValue(draftLoopCountFor(model))) {
        retryControl.value = loopCountValue(draftLoopCountFor(model));
      }
      const del = row.querySelector('[data-delete-model]');
      del.disabled = state.editLockedModels.has(model);
      del.title = state.editLockedModels.has(model) ? 'Running when editing started' : '';
      row.classList.toggle('dragging', state.dragModel === model);
    }
    function unanimatedRowRect(row) {
      const rect = row.getBoundingClientRect();
      const transform = getComputedStyle(row).transform;
      if (!transform || transform === 'none' || typeof DOMMatrixReadOnly !== 'function') return rect;
      try {
        const matrix = new DOMMatrixReadOnly(transform);
        return { top: rect.top - matrix.m42, height: rect.height };
      } catch (_) {
        return rect;
      }
    }
    function modelInsertionIndex(tbody, clientY) {
      const rows = [...tbody.querySelectorAll('[data-model-row]')].filter(row => row.dataset.modelRow !== state.dragModel);
      for (let index = 0; index < rows.length; index++) {
        const rect = unanimatedRowRect(rows[index]);
        if (clientY < rect.top + rect.height / 2) return index;
      }
      return rows.length;
    }
    function installDropTarget(tbody) {
      tbody.addEventListener('dragover', event => {
        if (!state.dragModel) return;
        cancelDragExpand();
        event.preventDefault();
        event.stopPropagation();
        event.dataTransfer.dropEffect = 'move';
        const groupIndex = Number(tbody.dataset.dropGroup || 0);
        const targetIndex = modelInsertionIndex(tbody, event.clientY);
        tbody.classList.toggle('drag-over', tbody.children.length === 0);
        if (moveDraftModelTo(state.dragModel, groupIndex, targetIndex)) renderModelsAnimated();
      });
      tbody.addEventListener('dragleave', () => tbody.classList.remove('drag-over'));
      tbody.addEventListener('drop', event => {
        event.preventDefault();
        tbody.classList.remove('drag-over');
        cleanupDragState();
      });
    }
    function installModelEditorDragSurface(host) {
      if (host.dataset.dragSurfaceInstalled === 'true') return;
      host.dataset.dragSurfaceInstalled = 'true';
      host.addEventListener('dragover', event => {
        if (!state.dragModel && !state.dragGroupID) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = 'move';
      }, { capture: true });
      host.addEventListener('drop', event => {
        if (!state.dragModel && !state.dragGroupID) return;
        event.preventDefault();
        cleanupDragState();
      });
    }
    function keepActiveEditorDragAllowed(event) {
      if (!state.editing || (!state.dragModel && !state.dragGroupID)) return;
      event.preventDefault();
      if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
    }
    function finishActiveEditorDrag(event) {
      if (!state.dragModel && !state.dragGroupID) return;
      event.preventDefault();
      cleanupDragState();
    }
    function installEditorDragGuard() {
      document.addEventListener('dragenter', keepActiveEditorDragAllowed, { capture: true });
      document.addEventListener('dragover', keepActiveEditorDragAllowed, { capture: true });
      document.addEventListener('drop', finishActiveEditorDrag, { capture: true });
    }
    function isGroupEndDropArea(section, clientY) {
      const headerRect = section.querySelector('.model-group-header').getBoundingClientRect();
      if (clientY >= headerRect.top && clientY <= headerRect.bottom) return true;
      const rows = [...section.querySelectorAll('tbody [data-model-row]')].filter(row => row.dataset.modelRow !== state.dragModel);
      if (!rows.length) return true;
      const lastRect = unanimatedRowRect(rows[rows.length - 1]);
      return clientY >= lastRect.top + lastRect.height / 2;
    }
    function cancelDragExpand(groupID = '') {
      if (groupID && state.dragExpandGroupID !== groupID) return;
      clearTimeout(state.dragExpandTimer);
      state.dragExpandTimer = null;
      state.dragExpandGroupID = '';
    }
    function scheduleDragExpand(section) {
      if (!state.dragModel) return;
      const groupIndex = Number(section.dataset.editGroup || 0);
      const group = state.draftGroups[groupIndex];
      if (!group || !state.collapsedGroups.has(groupKey(groupIndex, group))) {
        cancelDragExpand();
        return;
      }
      if (state.dragExpandTimer && state.dragExpandGroupID === group._id) return;
      cancelDragExpand();
      state.dragExpandGroupID = group._id;
      state.dragExpandTimer = setTimeout(() => {
        const groupID = state.dragExpandGroupID;
        state.dragExpandTimer = null;
        state.dragExpandGroupID = '';
        if (!state.editing || !state.dragModel) return;
        const currentIndex = state.draftGroups.findIndex(candidate => candidate._id === groupID);
        const currentGroup = state.draftGroups[currentIndex];
        if (!currentGroup) return;
        state.collapsedGroups.delete(groupKey(currentIndex, currentGroup));
        renderModels();
      }, 600);
    }
    function installGroupDropTarget(section) {
      section.addEventListener('dragover', event => {
        if (!state.dragModel || event.target.closest('[data-model-row]')) return;
        scheduleDragExpand(section);
        event.preventDefault();
        event.dataTransfer.dropEffect = 'move';
        if (!isGroupEndDropArea(section, event.clientY)) {
          section.classList.remove('drop-target');
          return;
        }
        const groupIndex = Number(section.dataset.editGroup || 0);
        const group = state.draftGroups[groupIndex];
        if (!group) return;
        section.classList.add('drop-target');
        const targetIndex = group.models.filter(model => model !== state.dragModel).length;
        if (moveDraftModelTo(state.dragModel, groupIndex, targetIndex)) renderModelsAnimated();
      });
      section.addEventListener('dragleave', event => {
        if (!section.contains(event.relatedTarget)) {
          section.classList.remove('drop-target');
          cancelDragExpand(section.dataset.editGroupId || '');
        }
      });
      section.addEventListener('drop', event => {
        event.preventDefault();
        section.classList.remove('drop-target');
        cleanupDragState();
      });
    }
    function installGroupDrag(section) {
      const handle = section.querySelector('[data-group-drag-handle]');
      handle.addEventListener('dragstart', event => {
        state.dragGroupID = section.dataset.editGroupId || '';
        section.classList.add('group-dragging');
        event.dataTransfer.effectAllowed = 'move';
        event.dataTransfer.setData('text/plain', state.dragGroupID);
      });
      section.addEventListener('dragover', event => {
        if (!state.dragGroupID || state.dragGroupID === section.dataset.editGroupId) return;
        event.preventDefault();
        event.stopPropagation();
        event.dataTransfer.dropEffect = 'move';
        section.classList.add('group-drop-target');
        const targetGroupIndex = Number(section.dataset.editGroup || 0);
        const rect = section.getBoundingClientRect();
        const targetIndex = targetGroupIndex + (event.clientY > rect.top + rect.height / 2 ? 1 : 0);
        if (moveDraftGroupTo(state.dragGroupID, targetIndex)) renderModelsAnimated();
      });
      section.addEventListener('dragleave', event => {
        if (!section.contains(event.relatedTarget)) section.classList.remove('group-drop-target');
      });
      section.addEventListener('drop', event => {
        if (!state.dragGroupID) return;
        event.preventDefault();
        section.classList.remove('group-drop-target');
        cleanupDragState();
      });
      handle.addEventListener('dragend', cleanupDragState);
    }
    function cleanupDragState() {
      cancelDragExpand();
      state.dragModel = '';
      state.dragGroupID = '';
      document.querySelectorAll('.dragging').forEach(row => row.classList.remove('dragging'));
      document.querySelectorAll('.drag-over').forEach(row => row.classList.remove('drag-over'));
      document.querySelectorAll('.drop-target').forEach(row => row.classList.remove('drop-target'));
      document.querySelectorAll('.group-dragging').forEach(row => row.classList.remove('group-dragging'));
      document.querySelectorAll('.group-drop-target').forEach(row => row.classList.remove('group-drop-target'));
    }
    function moveDraftModelTo(model, targetGroupIndex, targetIndex) {
      if (!state.editing || !model) return false;
      const groups = state.draftGroups;
      const sourceGroupIndex = groups.findIndex(group => group.models.includes(model));
      const targetGroup = groups[targetGroupIndex];
      if (sourceGroupIndex < 0 || !targetGroup) return false;
      const sourceGroup = groups[sourceGroupIndex];
      const sourceIndex = sourceGroup.models.indexOf(model);
      if (sourceGroupIndex === targetGroupIndex && targetIndex === sourceIndex) return false;
      sourceGroup.models.splice(sourceIndex, 1);
      targetIndex = Math.max(0, Math.min(targetIndex, targetGroup.models.length));
      targetGroup.models.splice(targetIndex, 0, model);
      state.draftModels = flattenGroups(groups);
      return true;
    }
    function moveDraftGroupTo(groupID, targetIndex) {
      if (!state.editing || !groupID) return false;
      const groups = state.draftGroups;
      const sourceIndex = groups.findIndex(group => group._id === groupID);
      if (sourceIndex < 0) return false;
      if (targetIndex === sourceIndex || targetIndex === sourceIndex + 1) return false;
      const [group] = groups.splice(sourceIndex, 1);
      if (targetIndex > sourceIndex) targetIndex--;
      targetIndex = Math.max(0, Math.min(targetIndex, groups.length));
      groups.splice(targetIndex, 0, group);
      state.draftModels = flattenGroups(groups);
      return true;
    }
    function groupResultStats(group) {
      const stats = { success: 0, failed: 0, running: 0 };
      (group.models || []).forEach(model => {
        const res = resultFor(model);
        if (state.runningModels.has(model) && !terminalResultAvailable(model, res)) {
          stats.running++;
          return;
        }
        if (!res) return;
        if (res.success) stats.success++;
        else if (res.success === false) stats.failed++;
      });
      return stats;
    }
    function groupStatsHTML(group) {
      const stats = groupResultStats(group);
      const statHTML = (label, value, className, suffix = '') => '<span class="' + className + (value === 0 ? ' group-stat-empty' : '') + '">' + label + ': ' + value + suffix + '</span>';
      return statHTML('Success', stats.success, 'group-stat-success', ',') +
        statHTML('Failed', stats.failed, 'group-stat-failed', ',') +
        statHTML('Running', stats.running, 'group-stat-running');
    }
    function groupSelectionLabel(group) {
      const groupModels = group?.models || [];
      const selectedCount = groupModels.filter(model => state.selected.has(model)).length;
      return selectedCount + '/' + groupModels.length + ' selected';
    }
    function createModelsTable(models) {
      const groups = visibleGroups();
      if (modelTableNeedsReset('view')) {
        $('modelHost').innerHTML = '<div class="model-groups" id="modelGroups"></div>';
        rememberModelTable('view', models);
      }
      const host = $('modelGroups');
      const keep = new Set(groups.map((group, index) => String(index)));
      [...host.querySelectorAll('[data-view-group]')].forEach(section => {
        if (!keep.has(section.dataset.viewGroup)) section.remove();
      });
      groups.forEach((group, groupIndex) => {
        const groupID = String(groupIndex);
        let section = host.querySelector('[data-view-group="' + groupID + '"]');
        if (!section) section = createModelViewGroup(groupIndex);
        placeChildAt(host, section, groupIndex);
        updateModelViewGroup(section, group, groupIndex);
        const tbody = section.querySelector('tbody');
        group.models.forEach((model, modelIndex) => {
          let row = modelRow(model);
          if (!row) row = createModelRow(model);
          placeChildAt(tbody, row, modelIndex);
        });
        [...tbody.querySelectorAll('[data-model-row]')].forEach(row => {
          if (!group.models.includes(row.dataset.modelRow)) row.remove();
        });
      });
      rememberModelTable('view', models);
    }
    function createModelViewGroup(groupIndex) {
      const section = document.createElement('section');
      section.className = 'model-group';
      section.dataset.viewGroup = String(groupIndex);
      section.innerHTML = '<div class="model-group-header">' +
        '<div class="group-title"><span class="provider-icon-host"></span><span class="group-name"></span><span class="group-count"></span></div>' +
        '<div class="group-stats"></div>' +
        '</div><div class="model-group-body"><div class="model-group-body-inner"><table class="model-table"><thead><tr>' +
        '<th class="check"><input class="group-select-checkbox" data-select-group="' + groupIndex + '" type="checkbox" title="Select group"></th><th class="model-heading">Model</th><th class="result">Result</th><th class="progress">Progress</th>' +
        '<th class="result-time">Result time</th><th class="attempt-limit">Retries</th><th class="row-actions"></th>' +
        '</tr></thead><tbody></tbody></table></div></div>';
      const header = section.querySelector('.model-group-header');
      header.dataset.toggleHeader = String(groupIndex);
      header.addEventListener('click', event => {
        if (event.target.closest('input, select, button')) return;
        toggleGroupCollapsed(Number(header.dataset.toggleHeader || 0));
      });
      section.querySelector('[data-select-group]').addEventListener('change', event => toggleGroupSelection(groupIndex, event.target.checked));
      return section;
    }
    function updateModelViewGroup(section, group, groupIndex) {
      section.dataset.viewGroup = String(groupIndex);
      const key = groupKey(groupIndex, group);
      const collapsed = state.collapsedGroups.has(key);
      const header = section.querySelector('.model-group-header');
      header.classList.toggle('collapsed', collapsed);
      header.dataset.toggleHeader = String(groupIndex);
      section.querySelector('.provider-icon-host').innerHTML = providerIconHTML(group.provider);
      section.querySelector('.group-name').textContent = group.name || defaultGroupName();
      section.querySelector('.group-count').textContent = groupSelectionLabel(group);
      section.querySelector('.group-stats').innerHTML = groupStatsHTML(group);
      const select = section.querySelector('[data-select-group]');
      select.dataset.selectGroup = String(groupIndex);
      const selectedCount = group.models.filter(model => state.selected.has(model)).length;
      select.checked = group.models.length > 0 && selectedCount === group.models.length;
      select.indeterminate = selectedCount > 0 && selectedCount < group.models.length;
      const body = section.querySelector('.model-group-body');
      setGroupBodyCollapsed(body, collapsed);
    }
    function toggleGroupCollapsed(groupIndex) {
      const group = visibleGroups()[groupIndex];
      if (!group) return;
      const key = groupKey(groupIndex, group);
      if (state.collapsedGroups.has(key)) state.collapsedGroups.delete(key);
      else state.collapsedGroups.add(key);
      renderModels();
    }
    function toggleGroupSelection(groupIndex, checked) {
      const group = visibleGroups()[groupIndex];
      if (!group || state.editing) return;
      group.models.forEach(model => checked ? state.selected.add(model) : state.selected.delete(model));
      renderModels();
    }
    function createModelRow(model) {
      const row = document.createElement('tr');
      row.dataset.modelRow = model;

      const selectCell = document.createElement('td');
      selectCell.className = 'check';
      const select = document.createElement('input');
      select.type = 'checkbox';
      select.dataset.select = model;
      select.addEventListener('change', () => {
        select.checked ? state.selected.add(model) : state.selected.delete(model);
        updateSelectedCount();
      });
      selectCell.appendChild(select);

      const modelCell = document.createElement('td');
      modelCell.className = 'model';
      modelCell.title = model;
      modelCell.appendChild(text(model));

      const resultCell = document.createElement('td');
      resultCell.className = 'result';
      const progressCell = document.createElement('td');
      progressCell.className = 'progress';
      const timeCell = document.createElement('td');
      timeCell.className = 'result-time';

      const retryCell = document.createElement('td');
      retryCell.className = 'attempt-limit';
      retryCell.setAttribute('data-keepassxc-ignore', 'true');
      retryCell.innerHTML = loopCountControl(model, loopCountFor(model), false);
      const retryControl = retryCell.querySelector('[data-attempt-limit]');
      retryControl.addEventListener('change', () => {
        if (!state.config.model_loop_counts) state.config.model_loop_counts = {};
        state.config.model_loop_counts[model] = normalizeLoopCountChoice(retryControl.value);
        state.dirtyLoopCounts.add(model);
      });

      const actionCell = document.createElement('td');
      actionCell.className = 'row-actions';
      actionCell.innerHTML = '<div class="row-action-group">' +
        '<button type="button" class="secondary table-action" data-run-one="' + escapeText(model) + '">Run</button>' +
        '<button type="button" class="secondary table-action" data-stop-one="' + escapeText(model) + '">Stop</button>' +
        '</div>';
      actionCell.querySelector('[data-run-one]').addEventListener('click', event => {
        event.preventDefault();
        event.stopPropagation();
        startProbe([model]).catch(err => setMessage(err.message));
      });
      actionCell.querySelector('[data-stop-one]').addEventListener('click', event => {
        event.preventDefault();
        event.stopPropagation();
        stopProbe(model).catch(err => setMessage(err.message));
      });

      row.append(selectCell, modelCell, resultCell, progressCell, timeCell, retryCell, actionCell);
      return row;
    }
    function updateModelRow(model) {
      const row = modelRow(model);
      if (!row) return;
      const res = resultFor(model);
      const select = row.querySelector('[data-select]');
      select.checked = state.selected.has(model);
      const resultCell = row.querySelector('.result');
      replaceChildrenWithHTML(resultCell, statusPill(model));
      row.querySelector('.progress').textContent = displayProgress(model, res);
      row.querySelector('.result-time').textContent = res ? displayDateTime(res.updated_at) : '';
      const retryControl = row.querySelector('[data-attempt-limit]');
      if (document.activeElement !== retryControl && retryControl.value !== loopCountValue(loopCountFor(model))) {
        retryControl.value = loopCountValue(loopCountFor(model));
      }
      row.querySelector('[data-run-one]').disabled = state.editing;
      row.querySelector('[data-stop-one]').disabled = state.editing || !state.runningModels.has(model);
    }
    function renderModels() {
      const models = visibleModels();
      updateSelectedCount();
      if (state.editing) {
        renderModelEditor(models);
        setBusy(state.running);
        return;
      }
      if (!models.length) {
        $('modelHost').innerHTML = '<div class="empty">No models configured.</div>';
        resetModelTableState();
        return;
      }
      createModelsTable(models);
      models.forEach(updateModelRow);
      updateSelectedCount();
      setBusy(state.running);
    }
    function renderTaskViews() {
      renderLog();
      renderRunningModels();
      renderModels();
      updateFavicon();
    }
    function fillForm(config) {
      $('baseURL').value = config.base_url || '';
      $('listenAddr').value = config.listen_addr || '0.0.0.0:8080';
      $('timeoutSeconds').value = config.timeout_seconds || 120;
      $('batchMinIntervalSeconds').value = config.batch_min_interval_seconds ?? 5;
      $('maxOutputChars').value = config.max_output_chars || 4000;
      $('accessToken').value = config.token || '';
    }
    function applyTask(task) {
      pruneLocalTrust();
      task = reconcileOptimisticStarts(task || {});
      task = reconcileOptimisticStops(task || {});
      task = reconcileOptimisticClearedResults(task || {});
      handleSuccessNotifications(task || {});
      handleFailureFavicon(task || {});
      state.task = task || {};
      state.running = !!state.task.running;
      state.runningModels = new Set(state.task.running_models || []);
      state.results = new Map((state.task.results || []).map(res => [res.model, res]));
      state.logEntries = (state.task.logs || []).slice(0, maxLogEntries);
      renderTaskViews();
      connectTaskStream();
      schedulePoll();
    }
    function adoptServerInstance(instanceID) {
      const restarted = !!state.serverInstanceID;
      state.serverInstanceID = instanceID;
      state.lastServerRevision = 0;
      state.lastServerTask = {};
      state.optimisticStarts.clear();
      state.optimisticStops.clear();
      state.localStopLogs.clear();
      state.optimisticClearedResults.clear();
      state.dirtyLoopCounts.clear();
      state.handledFailureFaviconKey = '';
      state.failureFaviconPrimed = false;
      state.backgroundFailedFavicon = false;
      state.backgroundSuccessFavicon = false;
      if (restarted) state.pendingRestartNotice = true;
    }
    function acceptServerTask(task) {
      const instanceID = String(task?.instance_id || '');
      if (instanceID && instanceID !== state.serverInstanceID) adoptServerInstance(instanceID);
      const revision = Number(task?.revision || 0);
      if (revision < state.lastServerRevision) {
        applyTask(clientTaskCopy(state.lastServerTask));
        return false;
      }
      if (revision > state.lastServerRevision) state.lastServerRevision = revision;
      state.lastServerTask = clientTaskCopy(task || {});
      applyTask(task || {});
      return true;
    }
    function snapshotClientState() {
      return {
        task: state.task,
        lastServerTask: clientTaskCopy(state.lastServerTask),
        running: state.running,
        runningModels: new Set(state.runningModels),
        results: new Map(state.results),
        logEntries: [...state.logEntries],
        optimisticStarts: new Map(state.optimisticStarts),
        optimisticStops: new Map(state.optimisticStops),
        localStopLogs: new Map(state.localStopLogs),
        optimisticClearedResults: new Map(state.optimisticClearedResults),
        lastServerRevision: state.lastServerRevision,
      };
    }
    function restoreClientState(snapshot) {
      if (state.lastServerRevision > snapshot.lastServerRevision) return false;
      state.task = snapshot.task;
      state.lastServerTask = clientTaskCopy(snapshot.lastServerTask);
      state.running = snapshot.running;
      state.runningModels = new Set(snapshot.runningModels);
      state.results = new Map(snapshot.results);
      state.logEntries = [...snapshot.logEntries];
      state.optimisticStarts = new Map(snapshot.optimisticStarts);
      state.optimisticStops = new Map(snapshot.optimisticStops);
      state.localStopLogs = new Map(snapshot.localStopLogs);
      state.optimisticClearedResults = new Map(snapshot.optimisticClearedResults);
      state.lastServerRevision = snapshot.lastServerRevision;
      renderLog();
      renderRunningModels();
      renderModels();
      updateFavicon();
      return true;
    }
    function applyServerState(data) {
      state.config = mergeDirtyLoopCounts(data.config);
      state.selected = new Set([...state.selected].filter(model => visibleModels().includes(model)));
      initializeCollapsedGroups();
      $('configPath').textContent = data.config_path || 'config.json';
      fillForm(state.config);
      acceptServerTask(data.task || {});
      if (state.pendingRestartNotice) {
        state.pendingRestartNotice = false;
        setMessage('Backend restarted; state reloaded.');
      } else if (state.running) setMessage('Running ' + state.runningModels.size + ' model(s)...');
      else if (state.optimisticStops.size > 0) setMessage('Stopping ' + state.optimisticStops.size + ' model(s)...');
      else if (state.task?.id && state.task.error) setMessage('Last task failed: ' + state.task.error);
      else if (state.task?.id && state.task.finished_at) setMessage('Last task finished. ' + state.config.models.length + ' configured model(s)');
      else setMessage(state.config.models.length + ' configured model(s)');
      schedulePoll();
    }
    async function request(path, options = {}, timeoutMS = writeTimeoutMS) {
      const headers = new Headers(options.headers || {});
      headers.set('Content-Type', 'application/json');
      const token = accessToken();
      if (token) headers.set('Authorization', 'Bearer ' + token);
      const controller = new AbortController();
      const timer = setTimeout(() => controller.abort(), timeoutMS);
      let res;
      try {
        res = await fetch(path, { ...options, headers, signal: controller.signal });
      } catch (err) {
        if (err?.name === 'AbortError') throw new Error('Backend did not respond within ' + Math.round(timeoutMS / 1000) + 's.');
        throw new Error('Backend unreachable: ' + (err?.message || 'network error'));
      } finally {
        clearTimeout(timer);
      }
      const data = await res.json().catch(() => ({}));
      if (res.status === 401) throw new Error('Access token rejected; open the page with the current token link.');
      if (!res.ok) throw new Error(data.error || ('HTTP ' + res.status));
      return data;
    }
    async function loadState() {
      setMessage('Loading...');
      state.groupsCollapsedInitialized = false;
      applyServerState(await request('/api/state', {}, readTimeoutMS));
    }
    async function pollState() {
      try {
        applyServerState(await request('/api/state', {}, readTimeoutMS));
      } finally {
        schedulePoll();
      }
    }
    function initializeCollapsedGroups() {
      if (state.groupsCollapsedInitialized || state.editing) return;
      state.collapsedGroups = new Set(configGroups(state.config).map((group, index) => groupKey(index, group)));
      state.groupsCollapsedInitialized = true;
    }
    function orderedModelNames(models) {
      const wanted = new Set(models);
      const ordered = [];
      (state.config?.models || []).forEach(model => {
        if (wanted.has(model)) {
          ordered.push(model);
          wanted.delete(model);
        }
      });
      models.forEach(model => {
        if (wanted.has(model)) {
          ordered.push(model);
          wanted.delete(model);
        }
      });
      return ordered;
    }
    function optimisticStartProbe(models, loopCounts) {
      const currentTask = state.task || {};
      const taskModels = [...(currentTask.models || [])];
      const expiresAt = localTrustExpiresAt();
      const actionID = state.nextLocalActionID++;
      models.forEach(model => {
        state.optimisticClearedResults.delete(model);
        state.optimisticStops.delete(model);
        state.localStopLogs.delete(model);
        if (!taskModels.includes(model)) taskModels.push(model);
      });
      const runningModels = orderedModelNames([...state.runningModels, ...models]);
      const nextResults = new Map(state.results);
      models.forEach(model => {
        const result = { model, attempts: 1 };
        state.optimisticStarts.set(model, {
          expires_at: expiresAt,
          action_id: actionID,
          loop_count: normalizeLoopCount(loopCounts[model]),
          base_result_key: resultStateKey(state.results.get(model)),
          result,
        });
        nextResults.set(model, result);
      });
      const nextLoopCounts = { ...(currentTask.loop_counts || {}) };
      models.forEach(model => {
        nextLoopCounts[model] = normalizeLoopCount(loopCounts[model]);
      });
      state.task = { ...currentTask, running: true, models: taskModels, running_models: runningModels, results: [...nextResults.values()], logs: currentTask.logs || [], loop_counts: nextLoopCounts, finished_at: '', error: '' };
      state.running = true;
      state.runningModels = new Set(runningModels);
      state.results = nextResults;
      renderRunningModels();
      renderLog();
      renderModels();
      updateFavicon();
      return actionID;
    }
    function clientTaskCopy(task) {
      return {
        ...(task || {}),
        models: [...(task?.models || [])],
        running_models: [...(task?.running_models || [])],
        results: [...(task?.results || [])],
        logs: [...(task?.logs || [])],
        loop_counts: { ...(task?.loop_counts || {}) },
      };
    }
    function reconcileOptimisticStarts(task) {
      const next = clientTaskCopy(task);
      if (state.optimisticStarts.size === 0) return next;
      state.optimisticStarts.forEach((entry, model) => {
        if (!isTrustedLocalEntry(entry)) {
          state.optimisticStarts.delete(model);
          return;
        }
        const serverRunning = (next.running_models || []).includes(model);
        const serverResult = taskResultFor(next, model);
        const serverHasFreshResult = !!serverResult && !!serverResult.updated_at && resultStateKey(serverResult) !== (entry.base_result_key || '');
        if (!serverRunning && serverHasFreshResult) {
          state.optimisticStarts.delete(model);
          return;
        }
        if (!next.models.includes(model)) next.models.push(model);
        if (!next.running_models.includes(model)) next.running_models = orderedModelNames([...next.running_models, model]);
        if (!serverHasFreshResult) next.results = upsertClientResult(next.results, entry.result);
        next.loop_counts[model] = normalizeLoopCount(entry.loop_count);
      });
      next.running = next.running_models.length > 0;
      return next;
    }
    function optimisticClearResults() {
      const running = new Set(state.runningModels);
      const currentTask = clientTaskCopy(state.task || {});
      const keptResults = currentTask.results.filter(res => running.has(res.model));
      const expiresAt = localTrustExpiresAt();
      const actionID = state.nextLocalActionID++;
      currentTask.results.forEach(res => {
        if (!running.has(res.model)) state.optimisticClearedResults.set(res.model, { expires_at: expiresAt, action_id: actionID, base_result_key: resultStateKey(res) });
      });
      state.task = { ...currentTask, results: keptResults };
      state.results = new Map(keptResults.map(res => [res.model, res]));
      renderModels();
      updateFavicon();
      return actionID;
    }
    function canceledResultFor(model) {
      const res = resultFor(model) || {};
      const timestamp = new Date().toISOString();
      return {
        model,
        success: false,
        attempts: displayAttemptNumber(res.attempts || 1),
        duration_ms: 0,
        error: 'context canceled',
        updated_at: timestamp,
      };
    }
    function upsertClientResult(results, result) {
      const next = [...(results || [])];
      const index = next.findIndex(res => res.model === result.model);
      if (index >= 0) next[index] = result;
      else next.push(result);
      return next;
    }
    function isCanceledLogFor(entry, model) {
      const res = entry?.result || entry;
      return res?.model === model && isCanceledResult(res);
    }
    function reconcileOptimisticStops(task) {
      const next = clientTaskCopy(task);
      state.localStopLogs.forEach((entry, model) => {
        if (!state.optimisticStops.has(model)) {
          state.localStopLogs.delete(model);
          return;
        }
        if (next.logs.some(log => isCanceledLogFor(log, model))) {
          state.localStopLogs.delete(model);
          return;
        }
        if (!state.optimisticClearedResults.has(model)) next.results = upsertClientResult(next.results, entry.result);
        next.logs = [entry, ...next.logs.filter(log => !isCanceledLogFor(log, model))].slice(0, maxLogEntries);
      });
      state.optimisticStops.forEach((entry, model) => {
        if (!isTrustedLocalEntry(entry)) {
          state.optimisticStops.delete(model);
          state.localStopLogs.delete(model);
          return;
        }
        next.running_models = next.running_models.filter(runningModel => runningModel !== model);
        if (!state.optimisticClearedResults.has(model)) next.results = upsertClientResult(next.results, entry.result);
      });
      next.running = next.running_models.length > 0;
      return next;
    }
    function reconcileOptimisticClearedResults(task) {
      const next = clientTaskCopy(task);
      if (state.optimisticClearedResults.size === 0) return next;
      const running = new Set(next.running_models || []);
      next.results = next.results.filter(res => {
        const entry = state.optimisticClearedResults.get(res.model);
        if (!entry) return true;
        if (running.has(res.model) || !isTrustedLocalEntry(entry)) {
          state.optimisticClearedResults.delete(res.model);
          return true;
        }
        return false;
      });
      state.optimisticClearedResults.forEach((entry, model) => {
        if (running.has(model) || !isTrustedLocalEntry(entry)) {
          state.optimisticClearedResults.delete(model);
        }
      });
      return next;
    }
    function optimisticStopProbe(model) {
      optimisticStopProbes([model]);
    }
    function optimisticStopProbes(models) {
      const expiresAt = localTrustExpiresAt();
      const actionID = state.nextLocalActionID++;
      orderedModelNames([...new Set(models)]).forEach(model => {
        const result = canceledResultFor(model);
        const entry = { time: result.updated_at, loop_count: activeLoopCountFor(model), expires_at: expiresAt, action_id: actionID, result };
        state.optimisticStarts.delete(model);
        state.optimisticStops.set(model, entry);
        state.localStopLogs.set(model, entry);
      });
      applyTask(state.task || {});
      return actionID;
    }
    function settleOptimisticEntries(entries, models, actionID) {
      models.forEach(model => {
        if (entries.get(model)?.action_id === actionID) entries.delete(model);
      });
    }
    async function saveRuntime() {
      const cfg = { ...state.config };
      cfg.model_groups = configGroups(cfg);
      cfg.models = flattenGroups(cfg.model_groups);
      delete cfg.provider;
      cfg.base_url = $('baseURL').value.trim();
      cfg.listen_addr = $('listenAddr').value.trim() || '0.0.0.0:8080';
      cfg.timeout_seconds = Number($('timeoutSeconds').value) || 120;
      cfg.batch_min_interval_seconds = Math.max(0, Number($('batchMinIntervalSeconds').value) || 0);
      cfg.model_loop_counts = loopCountsForModels(cfg.models || [], cfg.model_loop_counts || {});
      cfg.max_output_chars = Number($('maxOutputChars').value) || 4000;
      cfg.token = $('accessToken').value.trim();
      state.config = await request('/api/config', { method: 'POST', body: JSON.stringify(cfg) });
      setAccessToken(state.config.token);
      connectTaskStream();
      clearDirtyLoopCounts();
      fillForm(state.config);
      renderModels();
      setMessage('Runtime saved.');
      schedulePoll();
    }
    async function addModel(name) {
      name = name.trim();
      if (!name || !state.editing) return;
      if (!state.draftModels.includes(name)) {
        if (!state.draftGroups.length) state.draftGroups.push({ _id: newDraftGroupID(), name: defaultGroupName(), provider: providerValue(''), models: [] });
        const selectedGroupID = $('newModelGroup').value;
        let groupIndex = state.draftGroups.findIndex(group => group._id === selectedGroupID);
        if (groupIndex < 0) groupIndex = Math.max(0, state.draftGroups.length - 1);
        state.draftGroups[groupIndex].models.push(name);
        state.draftModels = flattenGroups(state.draftGroups);
        state.draftModelLoopCounts[name] = 1;
      }
      $('newModel').value = '';
      renderModels();
      setMessage('Added ' + name);
    }
    function addModelGroup() {
      if (!state.editing) return;
      const base = 'Group';
      let index = state.draftGroups.length + 1;
      let name = base + ' ' + index;
      const names = new Set(state.draftGroups.map(group => group.name));
      while (names.has(name)) {
        index++;
        name = base + ' ' + index;
      }
      state.draftGroups.push({ _id: newDraftGroupID(), name, provider: providerValue(''), models: [] });
      updateAddGroupSelect();
      $('newModelGroup').value = state.draftGroups[state.draftGroups.length - 1]._id;
      renderModels();
      setMessage('Added group ' + name);
    }
    function deleteModel(model) {
      if (!state.editing || state.editLockedModels.has(model)) return;
      state.draftGroups.forEach(group => {
        group.models = group.models.filter(existing => existing !== model);
      });
      state.draftGroups = state.draftGroups.filter(group => group.models.length > 0 || state.draftGroups.length === 1);
      state.draftModels = flattenGroups(state.draftGroups);
      delete state.draftModelLoopCounts[model];
      state.selected.delete(model);
      renderModels();
      setMessage('Removed ' + model);
    }
    async function toggleModelEdit() {
      if (!state.config) return;
      if (!state.editing) {
        const viewGroups = configGroups(state.config);
        state.viewCollapsedBeforeEdit = new Set(state.collapsedGroups);
        state.editing = true;
        state.nextDraftGroupID = 1;
        state.draftGroups = viewGroups.map(group => ({ _id: newDraftGroupID(), name: group.name, provider: providerValue(group.provider), models: [...group.models] }));
        if (!state.draftGroups.length) state.draftGroups = [{ _id: newDraftGroupID(), name: defaultGroupName(), provider: providerValue(''), models: [] }];
        state.collapsedGroups = draftCollapsedGroupsFromView(viewGroups, state.draftGroups, state.viewCollapsedBeforeEdit);
        state.draftModels = flattenGroups(state.draftGroups);
        state.draftModelLoopCounts = loopCountsForModels(state.draftModels, state.config.model_loop_counts || {});
        state.editLockedModels = new Set(state.runningModels);
        state.selected = new Set();
        renderModels();
        setMessage('Editing models.');
        return;
      }
      const savedDraftGroups = state.draftGroups.filter(group => group.models.length > 0);
      const groups = savedDraftGroups.map(group => ({ name: (group.name || defaultGroupName()).trim() || defaultGroupName(), provider: providerValue(group.provider), models: [...group.models] }));
      const models = flattenGroups(groups);
      state.config = await request('/api/config', { method: 'POST', body: JSON.stringify({ ...state.config, model_groups: groups, models, model_loop_counts: loopCountsForModels(models, state.draftModelLoopCounts) }) });
      setAccessToken(state.config.token);
      connectTaskStream();
      clearDirtyLoopCounts();
      state.collapsedGroups = viewCollapsedGroupsFromDraft(savedDraftGroups, configGroups(state.config), state.collapsedGroups);
      state.viewCollapsedBeforeEdit = new Set();
      state.editing = false;
      state.draftGroups = [];
      state.draftModels = [];
      state.draftModelLoopCounts = {};
      state.editLockedModels = new Set();
      state.selected = new Set([...state.selected].filter(model => state.config.models.includes(model)));
      $('newModel').value = '';
      renderModels();
      setMessage('Models saved.');
      schedulePoll();
    }
    function cancelModelEdit() {
      if (!state.editing) return;
      state.collapsedGroups = new Set(state.viewCollapsedBeforeEdit);
      state.viewCollapsedBeforeEdit = new Set();
      state.editing = false;
      state.draftGroups = [];
      state.draftModels = [];
      state.draftModelLoopCounts = {};
      state.editLockedModels = new Set();
      $('newModel').value = '';
      renderModels();
      setMessage('Edit cancelled.');
    }
    async function startProbe(models) {
      models = [...new Set(models)].filter(model => model);
      if (!models.length || state.editing) return;
      const previous = snapshotClientState();
      const loopCounts = loopCountsForModels(models, state.config.model_loop_counts || {});
      const actionID = optimisticStartProbe(models, loopCounts);
      setMessage('Starting ' + models.length + ' model(s)...');
      schedulePoll();
      try {
        const data = await request('/api/probe', { method: 'POST', body: JSON.stringify({ models, model_loop_counts: loopCounts }) });
        clearDirtyLoopCounts(models);
        if (data.config) state.config = mergeDirtyLoopCounts(data.config);
        settleOptimisticEntries(state.optimisticStarts, models, actionID);
        acceptServerTask(data.task);
        setMessage('Probe task started.');
        schedulePoll();
      } catch (err) {
        settleOptimisticEntries(state.optimisticStarts, models, actionID);
        restoreClientState(previous);
        await pollState().catch(refreshErr => setMessage(refreshErr.message));
        throw err;
      }
    }
    async function retryProbe(model) {
      model = String(model || '').trim();
      if (!model || state.editing) return;
      const previous = snapshotClientState();
      const actionID = optimisticStartProbe([model], { [model]: 1 });
      setMessage('Retrying ' + model + '...');
      schedulePoll();
      try {
        const data = await request('/api/probe/retry', { method: 'POST', body: JSON.stringify({ model }) });
        settleOptimisticEntries(state.optimisticStarts, [model], actionID);
        acceptServerTask(data.task);
        setMessage('Retry started for ' + model + '.');
        schedulePoll();
      } catch (err) {
        settleOptimisticEntries(state.optimisticStarts, [model], actionID);
        restoreClientState(previous);
        await pollState().catch(refreshErr => setMessage(refreshErr.message));
        throw err;
      }
    }
    async function stopProbe(models) {
      models = Array.isArray(models) ? models : [models];
      models = orderedModelNames([...new Set(models)]).filter(model => state.runningModels.has(model));
      if (!models.length || state.editing) return;
      const previous = snapshotClientState();
      const actionID = optimisticStopProbes(models);
      const label = models.length === 1 ? models[0] : models.length + ' models';
      setMessage('Stopping ' + label + '...');
      schedulePoll();
      try {
        const data = await request('/api/probe/stop', { method: 'POST', body: JSON.stringify({ models }) });
        settleOptimisticEntries(state.optimisticStops, models, actionID);
        settleOptimisticEntries(state.localStopLogs, models, actionID);
        acceptServerTask(data.task);
        setMessage('Stopped ' + label + '.');
        schedulePoll();
      } catch (err) {
        settleOptimisticEntries(state.optimisticStops, models, actionID);
        settleOptimisticEntries(state.localStopLogs, models, actionID);
        restoreClientState(previous);
        await pollState().catch(refreshErr => setMessage(refreshErr.message));
        throw err;
      }
    }
    async function stopAllProbes() {
      return stopProbe(stoppableModels());
    }
    async function clearResults() {
      const previous = snapshotClientState();
      const actionID = optimisticClearResults();
      setMessage('Results cleared.');
      schedulePoll();
      try {
        const data = await request('/api/probe/results/clear', { method: 'POST', body: '{}' });
        state.optimisticClearedResults.forEach((entry, model) => {
          if (entry.action_id === actionID) state.optimisticClearedResults.delete(model);
        });
        acceptServerTask(data.task);
        setMessage('Results cleared.');
        schedulePoll();
      } catch (err) {
        state.optimisticClearedResults.forEach((entry, model) => {
          if (entry.action_id === actionID) state.optimisticClearedResults.delete(model);
        });
        restoreClientState(previous);
        await pollState().catch(refreshErr => setMessage(refreshErr.message));
        throw err;
      }
    }

    $('reloadBtn').addEventListener('click', () => loadState().catch(err => setMessage(err.message)));
    $('notificationBtn').addEventListener('click', () => requestNotificationPermission().catch(err => setMessage(err.message)));
    $('saveConfigBtn').addEventListener('click', () => saveRuntime().catch(err => setMessage(err.message)));
    $('clearResultsBtn').addEventListener('click', () => clearResults().catch(err => setMessage(err.message)));
    $('addForm').addEventListener('submit', event => { event.preventDefault(); addModel($('newModel').value).catch(err => setMessage(err.message)); });
    $('addGroupBtn').addEventListener('click', () => addModelGroup());
    $('runSelectedBtn').addEventListener('click', () => startProbe([...state.selected]).catch(err => setMessage(err.message)));
    $('stopAllBtn').addEventListener('click', () => stopAllProbes().catch(err => setMessage(err.message)));
    $('editModelsBtn').addEventListener('click', () => toggleModelEdit().catch(err => setMessage(err.message)));
    $('cancelEditBtn').addEventListener('click', () => cancelModelEdit());
    $('logList').addEventListener('click', event => {
      const btn = event.target.closest('[data-retry-log]');
      if (!btn) return;
      event.preventDefault();
      event.stopPropagation();
      retryProbe(btn.dataset.retryLog).catch(err => setMessage(err.message));
    });
    document.addEventListener('visibilitychange', handlePageAttentionChange);
    window.addEventListener('focus', handlePageAttentionChange);
    window.addEventListener('blur', handlePageAttentionChange);
    window.addEventListener('online', resyncState);
    window.addEventListener('focus', resyncState);
    document.addEventListener('visibilitychange', () => {
      if (isPageForeground()) resyncState();
    });
    window.addEventListener('beforeunload', closeTaskStream);
    renderLog();
    renderRunningModels();
    updateFavicon();
    updateNotificationButton();
    installEditorDragGuard();
    installNotificationPermissionPrompt();
    loadState().catch(err => setMessage(err.message));
  </script>
</body>
</html>`
