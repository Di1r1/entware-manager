// Entware Manager - модуль Сеть
// Copyright (c) 2026 Di1r1 — https://github.com/Di1r1/entware-manager
// Версия: 1.5
// Дата: 2026-04-04

const NETWORK = {
    intervalId: null,
    currentTab: 'interfaces',

    async init() {
        this.renderHTML();
        await this.loadData();
        this.attachEvents();
        this.enableTableSorting();
        this.loadConfig();
        this.initPingIndicators();
    },

    renderHTML() {
        const content = document.getElementById('content');
        content.innerHTML = `
            <h2 style="display: flex; align-items: center; gap: 8px;">
                <span class="stat-icon" style="width: 28px; height: 28px;">
                    <svg class="icon" width="28" height="28"><use href="/entware-manager/icons.svg?v=9#icon-router"/></svg>
                </span>
                Сеть
            </h2>
            <div style="background: var(--command-block-bg); padding: 1rem; border-radius: 12px; margin-bottom: 1rem;">
                <div style="display: flex; gap: 1rem; flex-wrap: wrap; align-items: center;">
                    <span><strong>Демон:</strong> <span id="daemon-status" class="stat-value-normal">загрузка...</span></span>
                    <button id="network-start" class="packages-delete-btn"><svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-play"/></svg> Запустить</button>
                    <button id="network-stop" class="packages-delete-btn"><svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-stop"/></svg> Остановить</button>
                    <button id="network-restart" class="packages-delete-btn"><svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-refresh"/></svg> Перезапустить</button>
                    <label class="service-watch-toggle" title="Запускать демон при загрузке роутера">
                        <input type="checkbox" id="network-autostart" style="display: none;">
                        <span class="toggle-slider"></span>
                        <span>Автозапуск при загрузке</span>
                    </label>
                    <span id="net-ping-row" style="display: inline-flex; align-items: center; gap: 10px; vertical-align: middle;"></span>
                    <label class="service-watch-toggle" title="Скрыть неизвестные интерфейсы" style="margin-left:auto;">
                        <input type="checkbox" id="hide-unknown-ifaces" style="display: none;">
                        <span class="toggle-slider"></span>
                    </label>
                </div>
            </div>
            <div id="network-tabs">
                <button class="tab-button active" data-tab="interfaces" id="tab-btn-interfaces">Интерфейсы</button>
                <button class="tab-button" data-tab="routes" id="tab-btn-routes">Маршруты</button>
                <button class="tab-button" data-tab="arp" id="tab-btn-arp">ARP</button>
                <button class="tab-button" data-tab="wifi" id="tab-btn-wifi">Wi-Fi</button>
                <button class="tab-button" data-tab="events" id="tab-btn-events">События</button>
                <button id="refresh-wifi" class="packages-delete-btn" style="margin-left:auto;display:none;"><svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-refresh"/></svg> Обновить</button>
            </div>
            <div id="network-content">
                <div id="tab-interfaces" class="tab-content active">
                    <div class="packages-table-wrapper">
                        <table class="packages-table">
                            <thead>
                                <tr><th>Интерфейс</th><th>Состояние</th><th>IP адрес</th><th>MAC</th><th>Тип</th><th>Скорость</th></tr>
                            </thead>
                            <tbody id="interfaces-tbody">
                                <tr><td colspan="6">Загрузка...</td></tr>
                            </tbody>
                        </table>
                    </div>
                </div>
                <div id="tab-routes" class="tab-content">
                    <div class="packages-table-wrapper">
                        <table class="packages-table">
                            <thead>
                                <tr><th>Назначение</th><th>Шлюз</th><th>Интерфейс</th><th>Метрика</th></tr>
                            </thead>
                            <tbody id="routes-tbody">
                                <tr><td colspan="4">Загрузка...</td></tr>
                            </tbody>
                        </table>
                    </div>
                </div>
                <div id="tab-arp" class="tab-content">
                    <div class="packages-table-wrapper">
                        <table class="packages-table">
                            <thead>
                                <tr><th>IP адрес</th><th>Имя</th><th>MAC адрес</th><th>Интерфейс</th><th>Состояние</th></tr>
                            </thead>
                            <tbody id="arp-tbody">
                                <tr><td colspan="5">Загрузка...</td></tr>
                            </tbody>
                        </table>
                    </div>
                </div>
                <div id="tab-wifi" class="tab-content">
                    <div class="packages-table-wrapper">
                        <table class="packages-table" style="table-layout: fixed;">
                            <thead>
                                <tr>
                                    <th style="width: 240px;">Имя</th>
                                    <th style="width: 100px;">IP адрес</th>
                                    <th style="width: 100px;">MAC адрес</th>
                                    <th style="width: 60px;">Сигнал (dBm)</th>
                                    <th style="width: 60px;">Стандарт</th>
                                    <th style="width: 60px;">Мбит/с</th>
                                    <th style="width: 60px;">Сегмент</th>
                                </tr>
                            </thead>
                            <tbody id="wifi-tbody">
                                <tr><td colspan="7">Загрузка...</td></tr>
                            </tbody>
                        </table>
                    </div>
                </div>
                <div id="tab-events" class="tab-content">
                    <div id="events-list" style="background: var(--pre-bg); padding: 1rem; border-radius: 8px; max-height: 400px; overflow-y: auto;">
                        <p>Загрузка событий...</p>
                    </div>
                    <button id="refresh-events" class="packages-delete-btn" style="margin-top: 1rem;"><svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-refresh"/></svg> Обновить</button>
                </div>
            </div>
        `;
    },

    async loadData() {
        await this.loadStatus();
        await this.loadInterfaces();
        await this.loadRoutes();
        await this.loadArp();
        await this.loadEvents();
        await this.loadWifi();
    },

    async loadStatus() {
        const statusSpan = document.getElementById('daemon-status');
        if (!statusSpan) return;
        
        try {
            const data = await apiGet('/network/status.cgi');
            
            if (data.running) {
                statusSpan.textContent = `Работает (PID: ${data.pid || '?'})`;
                statusSpan.className = 'stat-value-normal';
            } else {
                statusSpan.textContent = 'Остановлен';
                statusSpan.className = 'stat-value-warning';
            }
        } catch (e) {
            statusSpan.textContent = 'Ошибка';
            statusSpan.className = 'stat-value-critical';
        }
    },

    async loadInterfaces() {
        const tbody = document.getElementById('interfaces-tbody');
        if (!tbody) return;
        
        const hideUnknown = document.getElementById('hide-unknown-ifaces')?.checked;
        
        try {
            const data = await apiGet('/network/interfaces.cgi');
            
            if (data.interfaces && data.interfaces.length > 0) {
                let ifaces = data.interfaces;
                if (hideUnknown) {
                    ifaces = ifaces.filter(iface => iface.state !== 'UNKNOWN');
                }
                if (ifaces.length > 0) {
                    tbody.innerHTML = ifaces.map(iface => `
                        <tr>
                            <td><strong>${escapeHtml(iface.name)}</strong></td>
                            <td><span class="${iface.state === 'UP' ? 'stat-value-normal' : 'stat-value-critical'}">${escapeHtml(iface.state)}</span></td>
                            <td>${escapeHtml(iface.ip)}</td>
                            <td><code>${escapeHtml(iface.mac || '-')}</code></td>
                            <td>${escapeHtml(iface.type || '-')}${iface.ssid ? ` (${escapeHtml(iface.ssid)})` : ''}</td>
                            <td>${escapeHtml(iface.speed || '-')}</td>
                        </tr>
                    `).join('');
                } else {
                    tbody.innerHTML = '<tr><td colspan="6">Нет активных интерфейсов</td></tr>';
                }
            } else {
                tbody.innerHTML = '<tr><td colspan="6">Нет данных</td></tr>';
            }
        } catch (e) {
            tbody.innerHTML = '<tr><td colspan="6">Ошибка загрузки</td></tr>';
        }
    },

    async loadRoutes() {
        const tbody = document.getElementById('routes-tbody');
        if (!tbody) return;
        
        try {
            const data = await apiGet('/network/routes.cgi');
            
            if (data.routes && data.routes.length > 0) {
                tbody.innerHTML = data.routes.map(route => `
                    <tr>
                        <td><code>${escapeHtml(route.destination)}</code></td>
                        <td><code>${escapeHtml(route.gateway)}</code></td>
                        <td>${escapeHtml(route.interface)}</td>
                        <td>${route.metric ? escapeHtml(route.metric) : '-'}</td>
                    </tr>
                `).join('');
            } else {
                tbody.innerHTML = '<tr><td colspan="4">Нет данных</td></tr>';
            }
        } catch (e) {
            tbody.innerHTML = '<tr><td colspan="4">Ошибка загрузки</td></tr>';
        }
    },

    async loadWifi() {
        const tbody = document.getElementById('wifi-tbody');
        if (!tbody) return;
        const table = tbody.closest('table');
        const sortCol = table?.dataset?.sortCol !== undefined ? parseInt(table.dataset.sortCol) : null;
        const sortOrder = table?.dataset?.sortOrder || 'asc';
        // WiFi column types: Имя, IP адрес, MAC адрес, Сигнал (dBm), Стандарт, Мбит/с, Сегмент
        const columnTypes = ['string', 'ip', 'string', 'number', 'string', 'number', 'string'];
        const btn = document.getElementById('refresh-wifi');
        if (btn) {
            btn.disabled = true;
            btn.innerHTML = '<svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-refresh"/></svg> Обновление…';
        }
        try {
            const data = await apiGet('/network/wifi.cgi');
            const clients = data.clients || [];
            if (clients.length === 0) {
                tbody.innerHTML = '<tr><td colspan="7">Клиентов Wi-Fi не найдено</td></tr>';
                return;
            }
            tbody.innerHTML = clients.map(c => {
                const rssiColor = c.rssi >= -50 ? 'var(--success-color, #2ecc71)'
                    : c.rssi >= -70 ? 'var(--warning-color, #f39c12)' : 'var(--danger-color, #e74c3c)';
                return `<tr>
                    <td>${escapeHtml(c.name || c.hostname || '-')}</td>
                    <td><code>${escapeHtml(c.ip)}</code></td>
                    <td><code>${escapeHtml(c.mac)}</code></td>
                    <td style="color:${rssiColor};font-weight:600;">${c.rssi} dBm</td>
                    <td>${escapeHtml(c.mode || '-')}</td>
                    <td>${c.txrate > 0 ? c.txrate : '-'}</td>
                    <td>${escapeHtml(c.segment || '-')}</td>
                </tr>`;
            }).join('');
            if (sortCol !== null && typeof sortTableRows === 'function') {
                sortTableRows(table, sortCol, columnTypes[sortCol] || 'string', sortOrder);
            }
        } catch(e) {
            tbody.innerHTML = '<tr><td colspan="7" style="color:var(--danger-color);">Ошибка загрузки: ' + escapeHtml(e.message) + '</td></tr>';
        } finally {
            if (btn) {
                btn.disabled = false;
                btn.innerHTML = '<svg class="icon" width="16" height="16"><use href="/entware-manager/icons.svg?v=9#icon-refresh"/></svg> Обновить';
            }
        }
    },

    async loadArp() {
        const tbody = document.getElementById('arp-tbody');
        if (!tbody) return;
        
        try {
            const data = await apiGet('/network/arp.cgi');
            
            if (data.entries && data.entries.length > 0) {
                tbody.innerHTML = data.entries.map(entry => `
                    <tr>
                        <td><code>${escapeHtml(entry.ip)}</code></td>
                        <td>${escapeHtml(entry.name || '-')}</td>
                        <td><code>${escapeHtml(entry.mac)}</code></td>
                        <td>${escapeHtml(entry.interface)}</td>
                        <td>${escapeHtml(entry.state)}</td>
                    </tr>
                `).join('');
            } else {
                tbody.innerHTML = '<tr><td colspan="5">Таблица пуста</td></tr>';
            }
        } catch (e) {
            tbody.innerHTML = '<tr><td colspan="5">Ошибка загрузки</td></tr>';
        }
    },

    async loadEvents() {
        const container = document.getElementById('events-list');
        if (!container) return;
        
        try {
            const data = await apiGet('/network/events.cgi?limit=20');
            
            if (data.events && data.events.length > 0) {
                container.innerHTML = data.events.map(event => `
                    <div style="padding: 0.5rem; border-bottom: 1px solid var(--border-color);">
                        <span style="color: var(--text-muted);">${escapeHtml(event.timestamp)}</span>
                        <span style="padding: 0.1rem 0.3rem; border-radius: 3px; font-size: 0.75rem; margin-left: 0.5rem;
                            ${event.level === 'ERROR' ? 'background: #fee2e2; color: #b91c1c;' : ''}
                            ${event.level === 'WARN' ? 'background: #fef3c7; color: #92400e;' : ''}
                            ${event.level === 'INFO' ? 'background: #dcfce7; color: #166534;' : ''}
                        ">${escapeHtml(event.level)}</span>
                        <br>
                        <strong>${escapeHtml(event.service)}</strong>: ${escapeHtml(event.event)} ${escapeHtml(event.details)}
                    </div>
                `).join('');
            } else {
                container.innerHTML = '<p>Нет событий</p>';
            }
        } catch (e) {
            container.innerHTML = '<p>Ошибка загрузки событий</p>';
        }
    },

    async loadConfig() {
        try {
            const cfg = await apiGet('/network/config.cgi');
            this.config = cfg || {};
            const box = document.getElementById('network-autostart');
            if (box) box.checked = this.config.autostart === true;
        } catch(e) {
            console.error(e);
        }
    },

    // Индикаторы пинга в строке демона: кружок + время по каждому маяку
    // (число кружков = числу маяков из конфига; хост — только в tooltip).
    // fix v1.16.147 /palev
    initPingIndicators() {
        this.clearPingTimer();
        const poll = async () => {
            const row = document.getElementById('net-ping-row');
            if (!row) { this.clearPingTimer(); return; }   // страницу ушли
            let targets = null, stats = null;
            try {
                // POST: опрос СvЧЁТЧИКОМ (суточная статистика потерь; GET — 
                // read-only). Тело пустое — требования G3.
                const d = await apiPost('/network/ping.cgi', '');
                if (d && d.running === false) targets = [];   // демон остановлен → кружки исчезают
                else if (d && Array.isArray(d.targets)) targets = d.targets;
                if (d && d.stats && typeof d.stats.total === 'number') stats = d.stats;
            } catch(e) {
                // сеть/сессия моргнула — сохраняем последнее состояние (не мигаем)
                return;
            }
            let html = (targets || []).map(t => {
                const h = escapeHtml(t.host || '');
                const ms = (t.ok && typeof t.ms === 'number' && t.ms >= 0)
                    ? escapeHtml((Math.round(t.ms * 10) / 10) + ' мс')
                    : '—';
                const cls = t.ok ? 'ping-dot' : 'ping-dot down';
                const tip = t.ok ? h + ' — ' + ms : h + ' — нет ответа';
                return '<span class="ping-item" title="' + escapeHtml(tip) + '">' +
                       '<span class="' + cls + '"></span><span class="ping-ms">' + ms + '</span></span>';
            }).join('');
            if (stats && stats.total > 0) {
                const pct = Math.round((stats.failed / stats.total) * 1000) / 10;
                const day = pct === 0 ? 'без потерь' : 'потери ' + pct + '%';
                html += '<span class="ping-day" title="' + escapeHtml(
                    'За сутки: опросов ' + stats.total + ', с промахом ' + stats.failed
                ) + '">' + escapeHtml(day) + '</span>';
            }
            row.innerHTML = html;
        };
        poll();
        this._pingTimer = setInterval(poll, 10000);
    },

    clearPingTimer() {
        if (this._pingTimer) { clearInterval(this._pingTimer); this._pingTimer = null; }
    },

    async saveAutostart(checked) {
        if (!this.config) this.config = {};
        this.config.autostart = !!checked;
        try {
            const res = await apiPostJSON('/network/config.cgi', this.config);
            if (res && res.status === 'ok') {
                Toast.show(checked ? 'Автозапуск включён' : 'Автозапуск выключен');
            } else {
                Toast.show('Ошибка сохранения автозапуска', true);
            }
        } catch (err) {
            Toast.show('Ошибка соединения: ' + err.message, true);
        }
    },

    attachEvents() {
        document.getElementById('network-start')?.addEventListener('click', () => this.doAction('start'));
        document.getElementById('network-stop')?.addEventListener('click', () => this.doAction('stop'));
        document.getElementById('network-restart')?.addEventListener('click', () => this.doAction('restart'));
        document.getElementById('network-autostart')?.addEventListener('change', (e) => this.saveAutostart(e.target.checked));
        document.getElementById('refresh-events')?.addEventListener('click', () => this.loadEvents());
        document.getElementById('refresh-wifi')?.addEventListener('click', () => this.loadWifi());
        
        document.getElementById('hide-unknown-ifaces')?.addEventListener('change', () => {
            this.loadInterfaces();
        });
        
        ['interfaces', 'routes', 'arp', 'wifi', 'events'].forEach(tab => {
            const btn = document.getElementById('tab-btn-' + tab);
            if (btn) {
                btn.onclick = (e) => {
                    e.preventDefault();
                    switchNetworkTab(btn, tab);
                };
            }
        });
    },

    enableTableSorting() {
        const tables = [
            { tbody: 'interfaces-tbody', types: ['string', 'string', 'ip', 'string', 'string', 'speed'] },
            { tbody: 'routes-tbody', types: ['ip', 'ip', 'string', 'number'] },
            { tbody: 'arp-tbody', types: ['ip', 'string', 'string', 'string', 'string'] },
            { tbody: 'wifi-tbody', types: ['string', 'ip', 'string', 'number', 'string', 'number', 'string'] },
        ];

        tables.forEach(cfg => {
            const tbody = document.getElementById(cfg.tbody);
            if (!tbody) return;
            const table = tbody.closest('table');
            if (!table || table.dataset.sortable) return;
            table.dataset.sortable = 'true';

            const headers = table.querySelectorAll('thead th');
            headers.forEach((th, idx) => {
                th.style.cursor = 'pointer';
                th.addEventListener('click', () => {
                    sortTable(table, idx, cfg.types[idx] || 'string');
                });
            });
        });
    },

    async doAction(action) {
        console.log('doAction called with:', action);
        const btn = document.getElementById(`network-${action}`);
        if (btn) btn.disabled = true;
        
        try {
            const data = await apiPost('/network/action.cgi', 'action=' + action);
            
            if (data.status === 'ok') {
                Toast.show(data.message);
                await this.loadStatus();
                await this.loadEvents();
            } else {
                Toast.show(data.message || 'Ошибка', true);
            }
        } catch (e) {
            console.error('Error in doAction:', e);
            Toast.show('Ошибка: ' + e.message, true);
        }
        
        if (btn) btn.disabled = false;
    },
};

function initNetworkTab() {
    NETWORK.init();
}

function switchNetworkTab(btn, tabName) {
    console.log('Tab clicked:', tabName);
    document.querySelectorAll('#network-tabs .tab-button').forEach(b => b.classList.remove('active'));
    document.querySelectorAll('#network-content .tab-content').forEach(c => c.classList.remove('active'));
    
    btn.classList.add('active');
    const contentEl = document.getElementById('tab-' + tabName);
    if (contentEl) {
        contentEl.classList.add('active');
    }
    
    // Загрузка данных при переключении на вкладку Wi-Fi
    if (tabName === 'wifi' && typeof NETWORK !== 'undefined') {
        NETWORK.loadWifi();
    }

    // Кнопка «Обновить» видна только на вкладке Wi-Fi
    const rw = document.getElementById('refresh-wifi');
    if (rw) rw.style.display = tabName === 'wifi' ? '' : 'none';

    NETWORK.currentTab = tabName;
}
