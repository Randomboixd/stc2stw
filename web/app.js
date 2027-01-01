const state = {
  ready: false,
  files: [],
  output: "",
  upgrade: null,
};

const els = {
  addCreatorNotes: document.querySelector("#add-creator-notes"),
  convertButton: document.querySelector("#convert-button"),
  downloadButton: document.querySelector("#download-button"),
  fileInput: document.querySelector("#input-files"),
  fileList: document.querySelector("#file-list"),
  massMode: document.querySelector("#mass-mode"),
  noCompact: document.querySelector("#no-compact"),
  output: document.querySelector("#output"),
  position: document.querySelector("#position"),
  status: document.querySelector("#status"),
  updateLorebook: document.querySelector("#update-lorebook"),
  upgradeFile: document.querySelector("#upgrade-file"),
  upgradeFileStatus: document.querySelector("#upgrade-file-status"),
  upgradePicker: document.querySelector("#upgrade-picker"),
};

async function boot() {
  try {
    setStatus("Loading WebAssembly runtime...");
    await loadWasm();
    state.ready = true;
    setStatus("Ready. Add one file or several, then convert.");
    render();
  } catch (error) {
    setStatus(`Failed to start WebAssembly: ${error.message}`);
  }
}

async function loadWasm() {
  const go = new Go();
  const response = await fetch("./stc2stw.wasm");
  const result = await WebAssembly.instantiateStreaming(response, go.importObject);
  const runPromise = go.run(result.instance);

  for (let attempt = 0; attempt < 50; attempt += 1) {
    if (globalThis.stc2stw) {
      return;
    }
    await new Promise((resolve) => window.setTimeout(resolve, 10));
  }

  await runPromise;
  throw new Error("WASM API did not initialize");
}

async function handleFiles(event) {
  const nextFiles = [];
  for (const file of event.target.files) {
    const data = new Uint8Array(await file.arrayBuffer());
    const entry = {
      data,
      name: file.name,
      personaName: "",
      personas: [],
      kind: guessKind(file.name),
    };

    if (entry.kind === "json") {
      const probe = globalThis.stc2stw.listPersonas(file.name, data);
      if (probe.ok && probe.personas.length > 0) {
        entry.kind = "persona";
        entry.personas = probe.personas;
      } else {
        entry.kind = "card-json";
      }
    }

    nextFiles.push(entry);
  }

  state.files = nextFiles;
  resetOutput();
  setStatus(nextFiles.length ? "Files loaded. Review any persona selections, then convert." : "Ready.");
  render();
}

async function handleUpdateToggle() {
  const enabled = els.updateLorebook.checked;
  els.upgradePicker.hidden = !enabled;
  if (!enabled) {
    clearUpgradeFile();
  }
  resetOutput();
  setStatus(enabled ? "Pick the generated lorebook to update." : "Update disabled.");
  render();
}

async function handleUpgradeFile(event) {
  const file = event.target.files[0];
  if (!file) {
    clearUpgradeFile();
    return;
  }

  const data = new Uint8Array(await file.arrayBuffer());
  state.upgrade = { data, name: file.name };
  els.upgradeFileStatus.innerHTML = `<small>Merging into <strong>${escapeHTML(file.name)}</strong>.</small>`;
  resetOutput();
  setStatus("Lorebook selected. Convert to update it.");
  render();
}

function clearUpgradeFile() {
  state.upgrade = null;
  els.upgradeFile.value = "";
  els.upgradeFileStatus.innerHTML = "<small>No existing lorebook selected.</small>";
}

function resetOutput() {
  state.output = "";
  els.output.value = "";
  disableDownload();
}

function guessKind(name) {
  const lower = name.toLowerCase();
  if (lower.endsWith(".png")) {
    return "card-png";
  }
  if (lower.endsWith(".json")) {
    return "json";
  }
  return "unknown";
}

function render() {
  renderFiles();
  els.convertButton.disabled = !state.ready || !state.files.length;
}

function renderFiles() {
  els.fileList.replaceChildren();
  if (!state.files.length) {
    const empty = document.createElement("small");
    empty.textContent = "No files loaded yet.";
    els.fileList.append(empty);
    return;
  }

  for (const [index, file] of state.files.entries()) {
    const article = document.createElement("article");

    const title = document.createElement("p");
    title.innerHTML = `<strong>${escapeHTML(file.name)}</strong><br><small>${labelForKind(file.kind)}</small>`;
    article.append(title);

    if (file.kind === "persona") {
      const label = document.createElement("label");
      label.textContent = "Persona to convert";

      const select = document.createElement("select");
      const blank = document.createElement("option");
      blank.value = "";
      blank.textContent = "Choose a persona";
      select.append(blank);

      for (const name of file.personas) {
        const option = document.createElement("option");
        option.value = name;
        option.textContent = name;
        if (file.personaName === name) {
          option.selected = true;
        }
        select.append(option);
      }

      select.addEventListener("change", () => {
        state.files[index].personaName = select.value;
      });

      label.append(select);
      article.append(label);
    }

    els.fileList.append(article);
  }
}

function labelForKind(kind) {
  switch (kind) {
    case "card-png":
      return "character card PNG";
    case "card-json":
      return "character card JSON";
    case "persona":
      return "persona export JSON";
    default:
      return "unsupported";
  }
}

function buildPayload() {
  return {
    inputs: state.files.map((file) => ({
      data: file.data,
      name: file.name,
      personaName: file.personaName,
    })),
    options: {
      addCreatorNotes: els.addCreatorNotes.checked,
      noCompact: els.noCompact.checked,
      position: els.position.value,
      upgrade: els.updateLorebook.checked && state.upgrade ? state.upgrade.data : null,
    },
  };
}

function validateState() {
  if (!state.files.length) {
    return "Add at least one file.";
  }
  if (!els.massMode.checked && state.files.length > 1) {
    return "Multiple inputs require mass mode.";
  }
  if (els.updateLorebook.checked && !state.upgrade) {
    return "Pick the generated lorebook to update.";
  }

  for (const file of state.files) {
    if (file.kind === "persona" && !file.personaName) {
      return `Choose a persona for ${file.name}.`;
    }
    if (file.kind === "unknown") {
      return `${file.name} is not a supported input type.`;
    }
  }

  return "";
}

function convertNow() {
  const validationError = validateState();
  if (validationError) {
    setStatus(validationError);
    return;
  }

  setStatus("Converting...");
  const result = globalThis.stc2stw.convert(buildPayload());
  if (!result.ok) {
    setStatus(result.error);
    return;
  }

  state.output = result.output;
  els.output.value = result.output;
  enableDownload(result.output);
  setStatus("Conversion complete.");
}

function enableDownload(text) {
  const blob = new Blob([text], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  if (els.downloadButton.dataset.url) {
    URL.revokeObjectURL(els.downloadButton.dataset.url);
  }
  els.downloadButton.href = url;
  els.downloadButton.dataset.url = url;
  els.downloadButton.removeAttribute("aria-disabled");
}

function disableDownload() {
  if (els.downloadButton.dataset.url) {
    URL.revokeObjectURL(els.downloadButton.dataset.url);
    delete els.downloadButton.dataset.url;
  }
  els.downloadButton.href = "#";
  els.downloadButton.setAttribute("aria-disabled", "true");
}

function setStatus(message) {
  els.status.innerHTML = `<small>${escapeHTML(message)}</small>`;
}

function escapeHTML(text) {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

els.fileInput.addEventListener("change", handleFiles);
els.updateLorebook.addEventListener("change", handleUpdateToggle);
els.upgradeFile.addEventListener("change", handleUpgradeFile);
els.convertButton.addEventListener("click", convertNow);
els.massMode.addEventListener("change", () => {
  const validationError = validateState();
  if (validationError) {
    setStatus(validationError);
  } else {
    setStatus("Options updated.");
  }
});

boot();
