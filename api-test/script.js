// script.js
document.addEventListener('DOMContentLoaded', () => {
    
    // --- STATE & CONFIGURATION ---
    const state = {
        authToken: '',
        currentEditor: null,
    };

    const DOM = {
        sidebarNav: document.getElementById('sidebar-nav'),
        mainContent: document.getElementById('main-content'),
        apiBaseUrlInput: document.getElementById('api-base-url'),
        authTokenDisplay: document.getElementById('auth-token-display'),
        themeToggle: document.getElementById('theme-toggle'),
    };

    // --- ROUTE DEFINITIONS ---
    const routeDefinitions = [
        { category: 'Auth', method: 'POST', path: '/api/auth/register', id: 'register', body: '{\n  "email": "new.user@example.com",\n  "password": "password123"\n}' },
        { category: 'Auth', method: 'POST', path: '/api/auth/login', id: 'login', body: '{\n  "email": "test@example.com",\n  "password": "123456"\n}', saveToken: { from: 'data.access_token' } },
        { category: 'Auth', method: 'GET', path: '/api/auth/logout', id: 'logout', requiresAuth: true },
        { category: 'Auth', method: 'GET', path: '/api/auth/refresh-token', id: 'refresh-token', requiresAuth: true, saveToken: { from: 'data.access_token' } },
        
        { category: 'User Management', method: 'GET', path: '/api/users/me', id: 'me', requiresAuth: true },
        { category: 'User Management', method: 'PATCH', path: '/api/users/me/change-name', id: 'change-name', requiresAuth: true, body: '{\n  "new_name": "My New Name"\n}' },
        { category: 'User Management', method: 'PATCH', path: '/api/users/me/change-password', id: 'change-password', requiresAuth: true, body: '{\n  "old_password": "your_current_password",\n  "new_password": "your_strong_new_password"\n}' },
        { category: 'User Management', method: 'GET', path: '/api/users/{id}', id: 'get-user-by-id', requiresAuth: true },
        { category: 'User Management', method: 'PATCH', path: '/api/users/{id}/activate', id: 'activate-user', requiresAuth: true },
        { category: 'User Management', method: 'PATCH', path: '/api/users/{id}/deactivate', id: 'deactivate-user', requiresAuth: true },
        { category: 'User Management', method: 'DELETE', path: '/api/users/{id}', id: 'delete-user', requiresAuth: true },
    ];

    // --- INITIALIZATION ---
    function init() {
        feather.replace();
        setupStateFromLocalStorage();
        setupEventListeners();
        populateSidebar();
    }

    // --- UI & STATE SETUP ---
    function setupStateFromLocalStorage() {
        const savedTheme = localStorage.getItem('theme');
        const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
        if ((savedTheme === 'dark') || (!savedTheme && prefersDark)) {
            DOM.themeToggle.checked = true;
        }
        applyTheme();

        const savedBaseUrl = localStorage.getItem('apiBaseUrl');
        DOM.apiBaseUrlInput.value = savedBaseUrl || 'https://localhost:8080';
    }
    
    function setupEventListeners() {
        DOM.themeToggle.addEventListener('change', toggleTheme);
        DOM.apiBaseUrlInput.addEventListener('input', (e) => localStorage.setItem('apiBaseUrl', e.target.value));
        
        DOM.sidebarNav.addEventListener('click', (e) => {
            const link = e.target.closest('.nav-link');
            if (link) {
                e.preventDefault();
                const currentActive = DOM.sidebarNav.querySelector('.nav-link.active');
                if (currentActive) currentActive.classList.remove('active');
                link.classList.add('active');
                renderRouteDetails(link.dataset.id);
            }
        });
    }

    function populateSidebar() {
        const categories = routeDefinitions.reduce((acc, route) => {
            (acc[route.category] = acc[route.category] || []).push(route);
            return acc;
        }, {});

        let navHtml = '';
        for (const category in categories) {
            navHtml += `
                <details class="nav-category" open>
                    <summary>${category}</summary>
                    ${categories[category].map(route => `
                        <a href="#" class="nav-link" data-id="${route.id}">
                            <span class="method method-${route.method}">${route.method}</span>
                            <span>${route.path}</span>
                        </a>
                    `).join('')}
                </details>
            `;
        }
        DOM.sidebarNav.innerHTML = navHtml;
    }

    function renderRouteDetails(routeId) {
        const route = routeDefinitions.find(r => r.id === routeId);
        if (!route) return;
        
        const needsBodyEditor = ['POST', 'PATCH', 'PUT'].includes(route.method);

        const paramRegex = /\{([^{}]+)\}/g;
        let paramInputsHtml = '';
        let match;
        while ((match = paramRegex.exec(route.path)) !== null) {
            if (paramInputsHtml === '') paramInputsHtml += `<div class="param-group"><h3 class="section-title">Path Parameters</h3>`;
            const paramName = match[1];
            paramInputsHtml += `
                <div class="form-group">
                    <label for="${route.id}-param-${paramName}"><code>${paramName}</code></label>
                    <input type="text" id="${route.id}-param-${paramName}" placeholder="Enter value for ${paramName}">
                </div>`;
        }
        if (paramInputsHtml !== '') paramInputsHtml += `</div>`;

        const bodyHtml = needsBodyEditor ? `
            <div class="body-group">
                <h3 class="section-title">Request Body</h3>
                <div id="${route.id}-body-editor"></div>
            </div>` : '';

        const html = `
            <div class="route-card">
                <div class="route-card-header">
                    <span class="method method-${route.method}">${route.method}</span>
                    <span class="route-card-path">${route.path}</span>
                </div>
                <div class="route-card-body">
                    ${paramInputsHtml}
                    ${bodyHtml}
                    <div class="body-error" id="${route.id}-body-error"></div>
                    <div class="actions">
                        <button class="send-btn" data-id="${route.id}">
                            <i data-feather="send" style="width: 18px;"></i>
                            <span>Send Request</span>
                        </button>
                    </div>
                    <div class="response-area" id="${route.id}-response" style="display: none;">
                        <div class="response-meta">
                            <strong>Status:</strong> <span id="${route.id}-status"></span>
                            <strong>Time:</strong> <span id="${route.id}-time"></span>
                        </div>
                        <div class="code-snippets">
                            <div class="tabs" id="${route.id}-tabs">
                                <button class="tab active" data-tab="response">Response</button>
                                <button class="tab" data-tab="curl">cURL</button>
                                <button class="tab" data-tab="fetch">Fetch</button>
                                <button class="tab" data-tab="axios">Axios</button>
                            </div>
                            <div id="${route.id}-tab-content">
                                <div class="tab-content active" data-tab-content="response"><pre><code class="language-json" id="${route.id}-body-result"></code></pre></div>
                                <div class="tab-content" data-tab-content="curl"><pre><code class="language-bash" id="${route.id}-curl-snippet"></code></pre></div>
                                <div class="tab-content" data-tab-content="fetch"><pre><code class="language-js" id="${route.id}-fetch-snippet"></code></pre></div>
                                <div class="tab-content" data-tab-content="axios"><pre><code class="language-js" id="${route.id}-axios-snippet"></code></pre></div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>`;
        DOM.mainContent.innerHTML = html;
        feather.replace();

        if (needsBodyEditor) {
            state.currentEditor = CodeMirror(document.getElementById(`${route.id}-body-editor`), {
                value: route.body || '{\n  \n}',
                mode: { name: "javascript", json: true },
                theme: document.body.classList.contains('dark-mode') ? "material-dark" : "default",
                lineNumbers: true,
                autoCloseBrackets: true,
                matchBrackets: true,
                indentUnit: 2,
                tabSize: 2,
            });
        }
        
        DOM.mainContent.querySelector('.send-btn').addEventListener('click', () => sendRequest(route.id));
        attachTabListeners(route.id);
    }

    function attachTabListeners(routeId) {
        const tabsContainer = document.getElementById(`${routeId}-tabs`);
        if (!tabsContainer) return;
        tabsContainer.addEventListener('click', (e) => {
            const tab = e.target.closest('.tab');
            if (tab) {
                tabsContainer.querySelector('.active').classList.remove('active');
                tab.classList.add('active');
                const contentContainer = document.getElementById(`${routeId}-tab-content`);
                contentContainer.querySelector('.active').classList.remove('active');
                contentContainer.querySelector(`[data-tab-content="${tab.dataset.tab}"]`).classList.add('active');
            }
        });
    }

    // --- THEME & STATE HANDLERS ---
    function toggleTheme() {
        localStorage.setItem('theme', DOM.themeToggle.checked ? 'dark' : 'light');
        applyTheme();
    }

    function applyTheme() {
        document.body.classList.toggle('dark-mode', DOM.themeToggle.checked);
        if (state.currentEditor) {
            state.currentEditor.setOption("theme", DOM.themeToggle.checked ? "material-dark" : "default");
        }
    }

    function updateAuthTokenUI(token) {
        state.authToken = token;
        DOM.authTokenDisplay.value = token;
    }

    // --- API REQUEST & RESPONSE LOGIC ---
    async function sendRequest(routeId) {
        const route = routeDefinitions.find(r => r.id === routeId);
        if (!route) return;

        const sendButton = DOM.mainContent.querySelector(`.send-btn[data-id="${routeId}"]`);
        sendButton.disabled = true;
        sendButton.innerHTML = `<i data-feather="loader" class="spin"></i><span>Sending...</span>`;
        feather.replace();
        
        document.getElementById(`${route.id}-response`).style.display = 'none';
        const bodyErrorEl = document.getElementById(`${route.id}-body-error`);
        bodyErrorEl.style.display = 'none';

        let finalPath = route.path;
        const paramRegex = /\{([^{}]+)\}/g;
        let match;
        while ((match = paramRegex.exec(route.path)) !== null) {
            const paramInput = document.getElementById(`${route.id}-param-${match[1]}`);
            finalPath = finalPath.replace(match[0], encodeURIComponent(paramInput.value));
        }
        const url = `${DOM.apiBaseUrlInput.value}${finalPath}`;
        
        const headers = { 'Content-Type': 'application/json' };
        if (route.requiresAuth && state.authToken) {
            headers['Authorization'] = `Bearer ${state.authToken}`;
        }
        
        let bodyContent = null;
        if (['POST', 'PATCH', 'PUT'].includes(route.method)) {
            try {
                // === THIS IS THE CORRECTED LINE ===
                bodyContent = state.currentEditor.getValue();
                // ==================================
                JSON.parse(bodyContent);
            } catch (e) {
                bodyErrorEl.textContent = `Invalid JSON: ${e.message}`;
                bodyErrorEl.style.display = 'block';
                sendButton.disabled = false;
                sendButton.innerHTML = `<i data-feather="send" style="width: 18px;"></i><span>Send Request</span>`;
                feather.replace();
                return;
            }
        }
        
        const requestOptions = { method: route.method, headers, credentials: 'include' };
        if (bodyContent) requestOptions.body = bodyContent;
        
        const startTime = Date.now();
        try {
            const response = await fetch(url, requestOptions);
            const data = await response.json();
            const endTime = Date.now();
            
            if (route.saveToken) {
                const token = route.saveToken.from.split('.').reduce((o, i) => o && o[i], data);
                if (token) updateAuthTokenUI(token);
            }
            
            displayResponse(route.id, { status: response.status, statusText: response.statusText, time: endTime - startTime, body: JSON.stringify(data, null, 2)}, { url, method: route.method, headers, body: bodyContent });
        } catch (err) {
            displayResponse(route.id, { status: 'Error', statusText: 'Network Error', time: Date.now() - startTime, body: `{\n  "error": "Failed to fetch. Check console for CORS or network issues.",\n  "message": "${err.message}"\n}`}, { url, method: route.method, headers, body: bodyContent });
        } finally {
            sendButton.disabled = false;
            sendButton.innerHTML = `<i data-feather="send" style="width: 18px;"></i><span>Send Request</span>`;
            feather.replace();
        }
    }
    
    function displayResponse(routeId, responseData, requestData) {
        document.getElementById(`${routeId}-response`).style.display = 'block';
        const statusEl = document.getElementById(`${routeId}-status`);
        statusEl.textContent = `${responseData.status} ${responseData.statusText}`;
        statusEl.className = `status ${responseData.status >= 200 && responseData.status < 300 ? 'status-success' : 'status-error'}`;
        document.getElementById(`${routeId}-time`).textContent = `${responseData.time}ms`;
        document.getElementById(`${routeId}-body-result`).textContent = responseData.body;
        
        const snippets = generateCodeSnippets(requestData);
        document.getElementById(`${routeId}-curl-snippet`).textContent = snippets.curl;
        document.getElementById(`${routeId}-fetch-snippet`).textContent = snippets.fetch;
        document.getElementById(`${routeId}-axios-snippet`).textContent = snippets.axios;

        Prism.highlightAll();
    }

    function generateCodeSnippets({ url, method, headers, body }) {
        const headerString = Object.entries(headers).map(([key, value]) => `  -H '${key}: ${value}'`).join(' \\\n');
        const curl = `curl --location --request ${method} '${url}' \\\n${headerString}${body ? ` \\\n  --data-raw '${body}'` : ''}`;
        const fetch = `const url = '${url}';\nconst options = {\n  method: '${method}',\n  headers: ${JSON.stringify(headers, null, 2)}${body ? `,\n  body: ${JSON.stringify(body)}` : ''}\n};\n\nfetch(url, options)\n  .then(res => res.json())\n  .then(json => console.log(json))\n  .catch(err => console.error('error:' + err));`;
        const axios = `import axios from 'axios';\n\nconst url = '${url}';\nconst options = {\n  method: '${method}',\n  headers: ${JSON.stringify(headers, null, 2)}${body ? `,\n  data: ${body}` : ''}\n};\n\naxios(url, options)\n  .then(response => {\n    console.log(response.data);\n  })\n  .catch(error => {\n    console.error(error);\n  });`;
        return { curl, fetch, axios };
    }

    init();
});