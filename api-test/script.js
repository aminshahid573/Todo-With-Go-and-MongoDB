document.addEventListener("DOMContentLoaded", () => {
  const state = {
    authToken: "",
    routes: [],
    history: [],
    currentRequestEditor: null,
    currentResponseEditor: null,
  };

  const DOM = {
    sidebar: document.getElementById("sidebar"),
    sidebarNav: document.getElementById("sidebar-nav"),
    historyNav: document.getElementById("history-nav"),
    mainContent: document.getElementById("main-content"),
    apiBaseUrlInput: document.getElementById("api-base-url"),
    authTokenDisplay: document.getElementById("auth-token-display"),
    themeToggle: document.getElementById("theme-toggle"),
    openSidebarBtn: document.getElementById("open-sidebar-btn"),
    closeSidebarBtn: document.getElementById("close-sidebar-btn"),
    routeModalOverlay: document.getElementById("route-modal-overlay"),
    modalTitle: document.getElementById("modal-title"),
    modalCloseBtn: document.getElementById("modal-close-btn"),
    routeForm: document.getElementById("route-form"),
    addRouteBtn: document.getElementById("add-route-btn"),
    routeSearch: document.getElementById("route-search"),
  };

  function init() {
    setupStateFromLocalStorage();
    setupEventListeners();
    populateSidebar();
    renderHistory();
    feather.replace();
  }

  function setupStateFromLocalStorage() {
    const savedTheme = localStorage.getItem("theme");
    if (
      savedTheme === "dark" ||
      (!savedTheme && window.matchMedia("(prefers-color-scheme: dark)").matches)
    )
      DOM.themeToggle.checked = true;
    applyTheme();

    DOM.apiBaseUrlInput.value =
      localStorage.getItem("apiBaseUrl") || "http://localhost:8080";
    state.history = JSON.parse(localStorage.getItem("apiHistory") || "[]");

    const storedRoutes = localStorage.getItem("apiRoutes");
    if (storedRoutes && JSON.parse(storedRoutes).length > 0) {
      state.routes = JSON.parse(storedRoutes);
    } else {
      const defaultRoutes = [
        {
          id: Date.now() + 1,
          category: "Auth",
          method: "POST",
          path: "/api/auth/register",
          body: '{\n  "name": "Your Name",\n  "email": "test@example.com",\n  "password": "password1234"\n}',
          requiresAuth: false,
        },
        {
          id: Date.now() + 2,
          category: "Auth",
          method: "POST",
          path: "/api/auth/login",
          body: '{\n  "email": "test@example.com",\n  "password": "password1234"\n}',
          requiresAuth: false,
          saveToken: { from: "data.access_token" },
        },
        {
          id: Date.now() + 3,
          category: "Auth",
          method: "GET",
          path: "/api/auth/logout",
          requiresAuth: true,
        },
        {
          id: Date.now() + 4,
          category: "Auth",
          method: "GET",
          path: "/api/auth/refresh-token",
          requiresAuth: true,
          saveToken: { from: "data.access_token" },
        },
        {
          id: Date.now() + 5,
          category: "User Management",
          method: "GET",
          path: "/api/users/me",
          requiresAuth: true,
        },
        {
          id: Date.now() + 6,
          category: "User Management",
          method: "PATCH",
          path: "/api/users/me/change-name",
          body: '{\n  "new_name": "My New Name"\n}',
          requiresAuth: true,
        },
        {
          id: Date.now() + 7,
          category: "User Management",
          method: "PATCH",
          path: "/api/users/me/change-password",
          body: '{\n  "old_password": "your_current_password",\n  "new_password": "a_strong_new_password"\n}',
          requiresAuth: true,
        },
        {
          id: Date.now() + 8,
          category: "User Management",
          method: "GET",
          path: "/api/users/{id}",
          requiresAuth: true,
        },
        {
          id: Date.now() + 9,
          category: "User Management",
          method: "PATCH",
          path: "/api/users/{id}/activate",
          requiresAuth: true,
        },
        {
          id: Date.now() + 10,
          category: "User Management",
          method: "PATCH",
          path: "/api/users/{id}/deactivate",
          requiresAuth: true,
        },
        {
          id: Date.now() + 11,
          category: "User Management",
          method: "DELETE",
          path: "/api/users/{id}",
          requiresAuth: true,
        },
        {
          id: Date.now() + 12,
          category: "User Management",
          method: "GET",
          path: "/api/users/sessions",
          requiresAuth: true,
        },
        {
          id: Date.now() + 13,
          category: "Todos",
          method: "GET",
          path: "/api/todos",
          requiresAuth: true,
        },
        {
          id: Date.now() + 14,
          category: "Todos",
          method: "GET",
          path: "/api/todos/{id}",
          requiresAuth: true,
        },
        {
          id: Date.now() + 15,
          category: "Todos",
          method: "POST",
          path: "/api/todos",
          body: '{\n  "title": "Sample Todo",\n  "content": "Todo description here",\n  "priority": "medium",\n  "due_date": "2025-12-31T23:59:59Z",\n  "tags": ["work", "important"]\n}',
          requiresAuth: true,
        },
        {
          id: Date.now() + 16,
          category: "Todos",
          method: "PUT",
          path: "/api/todos/{id}",
          body: '{\n  "title": "Updated Todo",\n  "content": "Updated description",\n  "priority": "high",\n  "due_date": "2025-12-31T23:59:59Z",\n  "tags": ["work", "urgent"]\n}',
          requiresAuth: true,
        },
        {
          id: Date.now() + 17,
          category: "Todos",
          method: "DELETE",
          path: "/api/todos/{id}",
          requiresAuth: true,
        },
        {
          id: Date.now() + 18,
          category: "Todos",
          method: "PATCH",
          path: "/api/todos/{id}/complete",
          requiresAuth: true,
        },
        {
          id: Date.now() + 19,
          category: "Todos",
          method: "PATCH",
          path: "/api/todos/{id}/incomplete",
          requiresAuth: true,
        },
      ];
      state.routes = defaultRoutes;
      saveRoutes();
    }
  }

  function saveRoutes() {
    localStorage.setItem("apiRoutes", JSON.stringify(state.routes));
    populateSidebar();
  }
  function saveHistory() {
    localStorage.setItem("apiHistory", JSON.stringify(state.history));
    renderHistory();
  }

  function setupEventListeners() {
    DOM.themeToggle.addEventListener("change", toggleTheme);
    DOM.apiBaseUrlInput.addEventListener("input", (e) =>
      localStorage.setItem("apiBaseUrl", e.target.value)
    );
    DOM.sidebar.addEventListener("click", handleSidebarClick);
    DOM.openSidebarBtn.addEventListener("click", () => {
      DOM.sidebar.classList.add("open");
      populateSidebar();
    });
    DOM.closeSidebarBtn.addEventListener("click", () => {
      DOM.sidebar.classList.remove("open");
    });

        document.querySelectorAll(".sidebar-tab").forEach((tab) => {
      tab.addEventListener("click", () => {
        document.querySelectorAll(".sidebar-tab").forEach((t) => t.classList.remove("active"));
        tab.classList.add("active");
        
        document.querySelectorAll(".sidebar-tab-content").forEach((content) => {
          content.classList.remove("active");
          if (content.getAttribute("data-tab-content") === tab.getAttribute("data-tab")) {
            content.classList.add("active");
            // Repopulate the appropriate content when switching tabs
            if (tab.getAttribute("data-tab") === "routes") {
              populateSidebar();
            } else if (tab.getAttribute("data-tab") === "workbench") {
              renderHistory();
            }
          }
        });
      });
    });

    DOM.addRouteBtn.addEventListener("click", () => openModal());
    DOM.modalCloseBtn.addEventListener("click", closeModal);
    DOM.routeModalOverlay.addEventListener("click", (e) => {
      if (e.target === DOM.routeModalOverlay) closeModal();
    });
    DOM.routeForm.addEventListener("submit", handleFormSubmit);
    DOM.routeSearch.addEventListener("input", (e) =>
      populateSidebar(e.target.value)
    );
    DOM.mainContent.addEventListener("click", handleMainContentClick);
  }

  function populateSidebar(filter = "") {
    const filteredRoutes = state.routes.filter(
      (r) =>
        r.path.toLowerCase().includes(filter.toLowerCase()) ||
        r.category.toLowerCase().includes(filter.toLowerCase())
    );
    const categories = filteredRoutes.reduce((acc, route) => {
      (acc[route.category] = acc[route.category] || []).push(route);
      return acc;
    }, {});
    DOM.sidebarNav.innerHTML = Object.entries(categories)
      .map(
        ([name, routes]) => `
            <details class="nav-category" open><summary>${name}</summary>
            ${routes
              .map(
                (route) => `
                <a href="#" class="nav-link" data-id="${route.id}" data-method="${route.method}">
                    <div class="nav-link-main"><span class="method method-${route.method}">${route.method}</span><span class="path">${route.path}</span></div>
                    <div class="actions"><button class="action-btn edit-btn" title="Edit Route"><i data-feather="edit-2" style="width:14px;"></i></button><button class="action-btn delete-btn" title="Delete Route"><i data-feather="trash-2" style="width:14px;"></i></button></div>
                </a>`
              )
              .join("")}
            </details>`
      )
      .join("");
    feather.replace();
  }

  function renderHistory() {
    DOM.historyNav.innerHTML = `<details class="nav-category" open><summary class="history-header"><span>History</span><button class="clear-history-btn" title="Clear history"><i data-feather="trash-2" style="width:14px;"></i></button></summary>${state.history
      .map(
        (item) =>
          `<a href="#" class="history-item" data-history-id="${item.id}"><span class="method method-${item.method}">${item.method}</span><span class="path">${item.path}</span></a>`
      )
      .join("")}</details>`;
    feather.replace();
  }

  function renderRouteDetails(routeId, historyItem = null) {
    const route = state.routes.find((r) => r.id === routeId);
    if (!route) return;

    const hasBodyEditor = ["POST", "PUT", "PATCH"].includes(route.method);
    const paramRegex = /\{([^{}]+)\}/g;
    let paramInputsHtml = "";
    const matches = [...route.path.matchAll(paramRegex)];
    if (matches.length > 0) {
      paramInputsHtml += `<div class="param-group"><h3 class="section-title">Path Parameters</h3>`;
      for (const match of matches)
        paramInputsHtml += `<div class="form-group"><label for="param-${match[1]}"><code>${match[1]}</code></label><input type="text" id="param-${match[1]}" value=""></div>`;
      paramInputsHtml += `</div>`;
    }

    DOM.mainContent.innerHTML = `
            <div class="route-card">
                <div class="route-card-header"><span class="method method-${
                  route.method
                }">${route.method}</span><span class="route-card-path">${
      route.path
    }</span></div>
                <div class="route-card-body">
                    ${paramInputsHtml}
                    <div class="kv-group" id="query-params-container"><h3 class="section-title">Query Parameters</h3><div id="query-params-list"></div><button class="add-kv-btn" data-type="query">Add Query Param</button></div>
                    <div class="kv-group" id="headers-container"><h3 class="section-title">Headers</h3><div id="header-params-list"></div><button class="add-kv-btn" data-type="header">Add Header</button></div>
                    ${
                      hasBodyEditor
                        ? `<div class="body-group"><h3 class="section-title">Request Body</h3><div id="request-body-editor"></div></div>`
                        : ""
                    }
                    <div class="body-error" id="body-error"></div>
                    <div class="actions"><button class="send-btn" data-id="${
                      route.id
                    }"><i data-feather="send"></i><span>Send Request</span></button></div>
                    <div class="response-area" id="response-area" style="display: none;">
                        <div class="response-meta"><strong>Status:</strong> <span id="status"></span><strong>Time:</strong> <span id="time"></span></div>
                        <div id="response-body-editor-wrapper"></div>
                        <div class="snippet-header">
                            <select id="snippet-select"><option value="curl">cURL</option><option value="fetch">Fetch</option><option value="axios">Axios</option></select>
                            <button class="copy-btn" id="copy-snippet-btn"><i data-feather="copy" style="width:16px;"></i><span>Copy</span></button>
                        </div>
                        <pre><code id="snippet-code" class="language-bash"></code></pre>
                    </div>
                </div>
            </div>`;
    feather.replace();

    if (hasBodyEditor)
      state.currentRequestEditor = CodeMirror(
        document.getElementById("request-body-editor"),
        {
          value: route.body || "{\n  \n}",
          mode: { name: "javascript", json: true },
          theme: document.body.classList.contains("dark-mode")
            ? "material-dark"
            : "default",
          lineNumbers: true,
          autoCloseBrackets: true,
        }
      );
    if (historyItem) {
      if (historyItem.params)
        Object.entries(historyItem.params).forEach(([k, v]) => {
          const i = document.getElementById(`param-${k}`);
          if (i) i.value = v;
        });
      if (historyItem.queryParams)
        historyItem.queryParams.forEach((p) =>
          addKvPair("query", p.key, p.value)
        );
      if (historyItem.headers)
        historyItem.headers.forEach((h) => addKvPair("header", h.key, h.value));
      if (historyItem.body && state.currentRequestEditor)
        state.currentRequestEditor.setValue(historyItem.body);
    }
    DOM.mainContent
      .querySelector(".send-btn")
      .addEventListener("click", () => sendRequest(route.id));
  }

  function openModal(routeId = null) {
    DOM.routeForm.reset();
    document.getElementById("route-id-input").value = "";
    if (routeId) {
      const route = state.routes.find((r) => r.id === routeId);
      DOM.modalTitle.textContent = "Edit Route";
      document.getElementById("route-id-input").value = route.id;
      document.getElementById("route-method-input").value = route.method;
      document.getElementById("route-path-input").value = route.path;
      document.getElementById("route-category-input").value = route.category;
      document.getElementById("route-body-input").value = route.body || "";
      document.getElementById("route-auth-input").checked =
        route.requiresAuth || false;
    } else {
      DOM.modalTitle.textContent = "Add New Route";
    }
    DOM.routeModalOverlay.classList.add("visible");
  }

  function closeModal() {
    DOM.routeModalOverlay.classList.remove("visible");
  }

  function handleFormSubmit(e) {
    e.preventDefault();
    const id = document.getElementById("route-id-input").value;
    const newRoute = {
      id: id ? parseInt(id) : Date.now(),
      method: document.getElementById("route-method-input").value,
      path: document.getElementById("route-path-input").value.trim(),
      category:
        document.getElementById("route-category-input").value.trim() ||
        "Uncategorized",
      body: document.getElementById("route-body-input").value || undefined,
      requiresAuth: document.getElementById("route-auth-input").checked,
    };
    if (id)
      state.routes = state.routes.map((r) =>
        r.id === newRoute.id ? newRoute : r
      );
    else state.routes.push(newRoute);
    saveRoutes();
    closeModal();
  }

  function handleSidebarClick(e) {
    const target = e.target.closest(
      ".nav-link, .history-item, .clear-history-btn, .edit-btn, .delete-btn"
    );
    if (!target) return;
    e.preventDefault();
    e.stopPropagation();

    if (target.matches(".nav-link")) {
      clearActiveLinks();
      target.classList.add("active");
      renderRouteDetails(parseInt(target.dataset.id));
      DOM.mainContent.scrollTo({ top: 0, behavior: "smooth" }); // [FIX] Scroll to top
      // Ensure routes stay visible by re-populating the sidebar
      populateSidebar();
      if (window.innerWidth <= 768) DOM.sidebar.classList.remove("open");
    }
    if (target.matches(".history-item")) {
      clearActiveLinks();
      target.classList.add("active");
      const item = state.history.find((h) => h.id == target.dataset.historyId);
      if (item) {
        renderRouteDetails(item.routeId, item);
        DOM.mainContent.scrollTo({ top: 0, behavior: "smooth" }); // [FIX] Scroll to top
      }
      if (window.innerWidth <= 768) DOM.sidebar.classList.remove("open");
    }
    if (target.matches(".clear-history-btn")) {
      if (confirm("Clear all request history?")) {
        state.history = [];
        saveHistory();
      }
    }
    if (target.matches(".edit-btn")) {
      openModal(parseInt(target.closest(".nav-link").dataset.id));
    }
    if (target.matches(".delete-btn")) {
      if (confirm("Delete this route?")) {
        state.routes = state.routes.filter(
          (r) => r.id !== parseInt(target.closest(".nav-link").dataset.id)
        );
        saveRoutes();
        DOM.mainContent.innerHTML =
          '<div class="welcome-screen"><i data-feather="box" class="welcome-icon"></i><h1>Route Deleted</h1><p>Select another route to continue.</p></div>';
        feather.replace();
      }
    }
  }

  function handleMainContentClick(e) {
    const addBtn = e.target.closest(".add-kv-btn");
    const removeBtn = e.target.closest(".remove-kv-btn");
    if (addBtn) addKvPair(addBtn.dataset.type);
    if (removeBtn) removeBtn.parentElement.remove();
  }

  function addKvPair(type, key = "", value = "") {
    const list = document.getElementById(`${type}-params-list`);
    if (!list) return;
    const div = document.createElement("div");
    div.className = "kv-pair";
    div.innerHTML = `<input type="text" data-key="${type}" placeholder="Key" value="${key}"><input type="text" data-value="${type}" placeholder="Value" value="${value}"><button class="remove-kv-btn" title="Remove"><i data-feather="x"></i></button>`;
    list.appendChild(div);
    feather.replace();
  }

  function getKvFromUI(type) {
    const pairs = [];
    document
      .querySelectorAll(`#${type}-params-list .kv-pair`)
      .forEach((pair) => {
        const keyInput = pair.querySelector(`input[data-key="${type}"]`);
        const valueInput = pair.querySelector(`input[data-value="${type}"]`);
        if (keyInput && keyInput.value)
          pairs.push({ key: keyInput.value, value: valueInput.value });
      });
    return pairs;
  }

  function clearActiveLinks() {
    document
      .querySelectorAll(".sidebar .active")
      .forEach((el) => el.classList.remove("active"));
  }
  function toggleTheme() {
    localStorage.setItem("theme", DOM.themeToggle.checked ? "dark" : "light");
    applyTheme();
  }
  function applyTheme() {
    document.body.classList.toggle("dark-mode", DOM.themeToggle.checked);
    [state.currentRequestEditor, state.currentResponseEditor].forEach(
      (editor) =>
        editor?.setOption(
          "theme",
          DOM.themeToggle.checked ? "material-dark" : "default"
        )
    );
  }
  function updateAuthTokenUI(token) {
    state.authToken = token;
    DOM.authTokenDisplay.value = token;
  }

  async function sendRequest(routeId) {
    const route = state.routes.find((r) => r.id === routeId);
    const sendButton = DOM.mainContent.querySelector(
      `.send-btn[data-id="${route.id}"]`
    );
    sendButton.disabled = true;
    sendButton.innerHTML = `<i data-feather="loader" class="spin"></i><span>Sending...</span>`;
    feather.replace();
    document.getElementById("response-area").style.display = "none";
    const bodyErrorEl = document.getElementById("body-error");
    if (bodyErrorEl) bodyErrorEl.style.display = "none";

    const pathParams = {};
    let finalPath = route.path;
    [...route.path.matchAll(/\{([^{}]+)\}/g)].forEach((match) => {
      const paramName = match[1];
      const input = document.getElementById(`param-${paramName}`);
      pathParams[paramName] = input.value;
      finalPath = finalPath.replace(match[0], encodeURIComponent(input.value));
    });

    const queryParams = getKvFromUI("query");
    const customHeaders = getKvFromUI("header");

    let bodyContent = null;
    if (["POST", "PUT", "PATCH"].includes(route.method)) {
      try {
        bodyContent = state.currentRequestEditor.getValue();
        JSON.parse(bodyContent);
      } catch (e) {
        bodyErrorEl.textContent = `Invalid JSON: ${e.message}`;
        bodyErrorEl.style.display = "block";
        sendButton.disabled = false;
        sendButton.innerHTML = `<i data-feather="send"></i><span>Send Request</span>`;
        feather.replace();
        return;
      }
    }

    const url = new URL(`${DOM.apiBaseUrlInput.value}${finalPath}`);
    queryParams.forEach((p) => url.searchParams.append(p.key, p.value));

    const finalHeaders = { "Content-Type": "application/json" };
    if (route.requiresAuth && state.authToken)
      finalHeaders["Authorization"] = `Bearer ${state.authToken}`;
    customHeaders.forEach((h) => (finalHeaders[h.key] = h.value));

    const requestOptions = {
      method: route.method,
      headers: finalHeaders,
      credentials: "include",
    };
    if (bodyContent) requestOptions.body = bodyContent;

    const requestData = {
      id: Date.now(),
      routeId: route.id,
      method: route.method,
      path: route.path,
      body: bodyContent,
      params: pathParams,
      queryParams,
      headers: customHeaders,
      url: url.toString(),
      finalHeaders,
    };
    addToHistory(requestData);
    const startTime = Date.now();
    try {
      const response = await fetch(url.toString(), requestOptions);
      const data = await response.json();
      if (route.saveToken) {
        const token = route.saveToken.from
          .split(".")
          .reduce((o, i) => o && o[i], data);
        if (token) updateAuthTokenUI(token);
      }
      displayResponse(requestData, {
        status: response.status,
        statusText: response.statusText,
        time: Date.now() - startTime,
        body: JSON.stringify(data, null, 2),
      });
    } catch (err) {
      displayResponse(requestData, {
        status: "Error",
        statusText: "Network Error",
        time: Date.now() - startTime,
        body: `{\n  "error": "Failed to fetch. Check console for CORS or network issues.",\n  "message": "${err.message}"\n}`,
      });
    } finally {
      sendButton.disabled = false;
      sendButton.innerHTML = `<i data-feather="send"></i><span>Send Request</span>`;
      feather.replace();
    }
  }

  function displayResponse(requestData, responseData) {
    document.getElementById("response-area").style.display = "block";
    document.getElementById(
      "status"
    ).textContent = `${responseData.status} ${responseData.statusText}`;
    document.getElementById("status").className = `status ${
      responseData.status >= 200 && responseData.status < 300
        ? "status-success"
        : "status-error"
    }`;
    document.getElementById("time").textContent = `${responseData.time}ms`;

    const responseEditorDiv = document.getElementById(
      "response-body-editor-wrapper"
    );
    responseEditorDiv.innerHTML = "";
    state.currentResponseEditor = CodeMirror(responseEditorDiv, {
      value: responseData.body,
      mode: { name: "javascript", json: true },
      theme: document.body.classList.contains("dark-mode")
        ? "material-dark"
        : "default",
      lineNumbers: true,
      readOnly: true,
      lineWrapping: true,
    });

    const snippetSelect = document.getElementById("snippet-select");
    const codeBlock = document.getElementById("snippet-code");
    const handleDropdown = (e) => {
      const snippetType = e.target.value;
      const snippets = generateCodeSnippets(requestData);
      codeBlock.textContent = snippets[snippetType];
      codeBlock.className = `language-${
        snippetType === "curl" ? "bash" : "js"
      }`;
      // Prism highlighting is not used in the original code, so commenting this out
      // if (window.Prism) Prism.highlightElement(codeBlock);
    };
    snippetSelect.onchange = handleDropdown;
    handleDropdown({ target: snippetSelect });
    document.getElementById("copy-snippet-btn").onclick = () =>
      copySnippetToClipboard();
  }

  function copySnippetToClipboard() {
    const code = document.getElementById("snippet-code").textContent;
    const copyBtn = document.getElementById("copy-snippet-btn");
    navigator.clipboard.writeText(code).then(() => {
      if (copyBtn.classList.contains("copied")) return;
      const originalHTML = copyBtn.innerHTML;
      copyBtn.classList.add("copied");
      copyBtn.innerHTML = `<i data-feather="check" style="width:16px;"></i> Copied!`;
      feather.replace();
      setTimeout(() => {
        copyBtn.classList.remove("copied");
        copyBtn.innerHTML = originalHTML;
        feather.replace();
      }, 2000);
    });
  }

  function addToHistory(requestData) {
    state.history.unshift(requestData);
    if (state.history.length > 20) state.history.pop();
    saveHistory();
  }

  function generateCodeSnippets({ url, method, finalHeaders, body }) {
    const headers = { ...finalHeaders };
    if (!body) delete headers["Content-Type"];
    const headerString = Object.entries(headers)
      .map(([key, value]) => `  -H '${key}: ${value}'`)
      .join(" \\\n");
    return {
      curl: `curl --location --request ${method} '${url}' \\\n${headerString}${
        body ? ` \\\n  --data-raw '${body}'` : ""
      }`,
      fetch: `fetch('${url}', {\n  method: '${method}',\n  headers: ${JSON.stringify(
        headers,
        null,
        2
      )}${body ? `,\n  body: ${JSON.stringify(body)}` : ""}\n});`,
      // [FIX] Corrected axios snippet to pass the JSON string directly to `data`.
      axios: `axios({\n  method: '${method}',\n  url: '${url}',\n  headers: ${JSON.stringify(
        headers,
        null,
        2
      )}${body ? `,\n  data: ${body}` : ""}\n});`,
    };
  }

  init();
});
