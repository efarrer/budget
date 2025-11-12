import { fetchData, postData } from './api.js';
import { getConfigHtml } from './config-templates.js';

let saveStatus;
let debounceTimer;

function debounce(func, delay) {
    return function() {
        const context = this;
        const args = arguments;
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => func.apply(context, args), delay);
    }
}

async function saveConfig() {
    saveStatus.textContent = 'Saving...';
    saveStatus.className = 'status-saving';

    const generalConfig = {
        name: document.querySelector('#configModal #appName').value,
        google_drive_client_id: document.querySelector('#configModal #googleDriveClientId').value,
        google_drive_client_secret: document.querySelector('#configModal #googleDriveClientSecret').value,
        google_drive_path: document.querySelector('#configModal #googleDrivePath').value,
        host_root_url: document.querySelector('#configModal #hostRootUrl').value
    };

    const { accounts, envelopes } = getAccountsAndEnvelopes();
    const orderingConfig = {
        accountOrder: accounts,
        envelopeOrder: envelopes
    };

    const hasDuplicateAccounts = new Set(orderingConfig.accountOrder).size !== orderingConfig.accountOrder.length;
    const hasDuplicateEnvelopes = new Set(orderingConfig.envelopeOrder).size !== orderingConfig.envelopeOrder.length;

    if (hasDuplicateAccounts) {
        alert('Duplicate account names are not allowed.');
        saveStatus.textContent = 'Error!';
        saveStatus.className = 'status-error';
        return;
    }

    if (hasDuplicateEnvelopes) {
        alert('Duplicate envelope names are not allowed.');
        saveStatus.textContent = 'Error!';
        saveStatus.className = 'status-error';
        return;
    }

    const paydayConfig = {
        paydays: getPaydayConfig()
    };

    const allConfigs = {
        general: generalConfig,
        ordering: orderingConfig,
        payday: paydayConfig
    };

    try {
        await postData('/save-configs', allConfigs);
        saveStatus.textContent = 'Saved';
        saveStatus.className = 'status-saved';
    } catch (error) {
        saveStatus.textContent = 'Error!';
        saveStatus.className = 'status-error';
    }
}

const debouncedSave = debounce(saveConfig, 1000);

function getAccountsAndEnvelopes() {
    const accounts = [...document.querySelectorAll('#configModal #account-order-list li')].map(li => li.querySelector('span:nth-of-type(2)').textContent);
    const envelopes = [...document.querySelectorAll('#configModal #envelope-order-list li')].map(li => li.querySelector('span:nth-of-type(2)').textContent);
    return { accounts, envelopes };
}

function getPaydayConfig() {
    const paydayForms = document.querySelectorAll('#configModal #payday-config-form > div');
    const paydays = [];
    paydayForms.forEach(form => {
        const payday = {
            name: form.querySelector('.payday-name input').value,
            accounts: [],
            envelopes: {}
        };
        const accountInputs = form.querySelectorAll('.payday-accounts > div');
        accountInputs.forEach(acc => {
            payday.accounts.push({
                name: acc.querySelector('span').textContent,
                amount: parseFloat(acc.querySelector('input').value)
            });
        });
        const envelopeInputs = form.querySelectorAll('.payday-envelopes > div');
        envelopeInputs.forEach(env => {
            payday.envelopes[env.querySelector('span').textContent] = parseFloat(env.querySelector('input').value);
        });
        paydays.push(payday);
    });
    return paydays;
}

function renderPaydayConfig(paydays, accounts, envelopes) {
    const paydayConfigForm = document.querySelector('#configModal #payday-config-form');
    let paydayHTML = '';
    paydays.forEach((payday, index) => {
        paydayHTML += `
            <div class="mb-4 p-4 border rounded-md">
                <div class="flex justify-between items-center">
                    <h3 class="text-xl font-semibold mb-2">Payday: ${payday.name}</h3>
                    <button class="remove-payday-btn btn btn-danger btn-sm">Remove</button>
                </div>
                <div class="mb-2 payday-name">
                    <label class="block text-lg font-semibold text-gray-700">Name</label>
                    <input type="text" value="${payday.name}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
                </div>
                <div class="mb-2 payday-accounts">
                    <label class="block text-lg font-semibold text-gray-700">Accounts</label>
                    ${accounts.map((accountName, index) => {
                        const account = payday.accounts.find(a => a.name === accountName);
                        const amount = account ? account.amount : 0;
                        const bgColor = index % 2 === 0 ? 'bg-gray-100' : 'bg-gray-200';
                        return `
                            <div class="flex items-center mt-1 p-2 rounded-md ${bgColor}">
                                <span class="ml-2 flex-1">${accountName}</span>
                                <input type="number" value="${amount}" class="ml-2 w-24 rounded-md border-gray-300 shadow-sm p-2">
                            </div>
                        `;
                    }).join('')}
                </div>
                <div class="mb-2 payday-envelopes">
                    <label class="block text-lg font-semibold text-gray-700">Envelopes</label>
                    ${envelopes.map((envelopeName, index) => {
                        const amount = payday.envelopes[envelopeName] || 0;
                        const bgColor = index % 2 === 0 ? 'bg-gray-100' : 'bg-gray-200';
                        return `
                            <div class="flex items-center mt-1 p-2 rounded-md ${bgColor}">
                                <span class="ml-2 flex-1">${envelopeName}</span>
                                <input type="number" value="${amount}" class="ml-2 w-24 rounded-md border-gray-300 shadow-sm p-2">
                            </div>
                        `;
                    }).join('')}
                </div>
            </div>
        `;
    });
    paydayConfigForm.innerHTML = paydayHTML;
}

function updatePaydayConfig() {
    const paydays = getPaydayConfig();
    const { accounts, envelopes } = getAccountsAndEnvelopes();
    renderPaydayConfig(paydays, accounts, envelopes);
}

async function loadConfig() {
    const config = await fetchData('/all-configs');
    if (config) {
        const generalConfigForm = document.querySelector('#configModal #general-config-form');
        const googleDrivePublishForm = document.querySelector('#configModal #google-drive-publish-form');
        const paydayConfigForm = document.querySelector('#configModal #payday-config-form');
        // General Config
        generalConfigForm.innerHTML = `
            <div class="mb-4">
                <label for="appName" class="block text-sm font-medium text-gray-700">App Name</label>
                <input type="text" id="appName" name="appName" value="${config.general.name}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
        `;

        // Google Drive Publishing Config
        googleDrivePublishForm.innerHTML = `
            <div class="mb-4">
                <label for="googleDriveClientId" class="block text-sm font-medium text-gray-700">Client ID</label>
                <input type="text" id="googleDriveClientId" name="googleDriveClientId" value="${config.general.google_drive_client_id || ''}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
            <div class="mb-4">
                <label for="googleDriveClientSecret" class="block text-sm font-medium text-gray-700">Client Secret</label>
                <input type="text" id="googleDriveClientSecret" name="googleDriveClientSecret" value="${config.general.google_drive_client_secret || ''}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
            <div class="mb-4">
                <label for="googleDrivePath" class="block text-sm font-medium text-gray-700">Drive Path</label>
                <input type="text" id="googleDrivePath" name="googleDrivePath" value="${config.general.google_drive_path || ''}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
            <div class="mb-4">
                <label for="hostRootUrl" class="block text-sm font-medium text-gray-700">Host Root URL</label>
                <input type="text" id="hostRootUrl" name="hostRootUrl" value="${config.general.host_root_url || ''}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
            <div class="mb-4">
                <button id="authorizeGoogleDrive" class="btn btn-primary">Authorize Google Drive</button>
            </div>
        `;

        document.querySelector('#authorizeGoogleDrive').addEventListener('click', (e) => {
            e.preventDefault();
            e.stopPropagation();
            window.location.href = '/api/google-drive-authorize';
        });

        // Ordering Config
        const accountOrderList = document.querySelector('#configModal #account-order-list');
        const envelopeOrderList = document.querySelector('#configModal #envelope-order-list');

        accountOrderList.innerHTML = '';
        config.ordering.accountOrder.forEach(account => {
            accountOrderList.innerHTML += `
                <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                    <span class="drag-handle cursor-move">&#9776;</span>
                    <span class="ml-2 flex-1">${account}</span>
                    <button class="delete-item btn btn-danger btn-sm">X</button>
                </li>
            `;
        });

        envelopeOrderList.innerHTML = '';
        config.ordering.envelopeOrder.forEach(envelope => {
            envelopeOrderList.innerHTML += `
                <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                    <span class="drag-handle cursor-move">&#9776;</span>
                    <span class="ml-2 flex-1">${envelope}</span>
                    <button class="delete-item btn btn-danger btn-sm">X</button>
                </li>
            `;
        });

        new Sortable(accountOrderList, {
            handle: '.drag-handle',
            animation: 150,
            onEnd: () => {
                updatePaydayConfig();
                debouncedSave();
            }
        });

        new Sortable(envelopeOrderList, {
            handle: '.drag-handle',
            animation: 150,
            onEnd: () => {
                updatePaydayConfig();
                debouncedSave();
            }
        });

        document.querySelector('#configModal #add-account-btn').addEventListener('click', () => {
            const newAccount = prompt('Enter new account name:');
            if (newAccount) {
                const existingAccounts = getAccountsAndEnvelopes().accounts;
                if (existingAccounts.includes(newAccount)) {
                    alert('An account with this name already exists.');
                    return;
                }
                accountOrderList.innerHTML += `
                    <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                        <span class="drag-handle cursor-move">&#9776;</span>
                        <span class="ml-2 flex-1">${newAccount}</span>
                        <button class="delete-item btn btn-danger btn-sm">X</button>
                    </li>
                `;
                updatePaydayConfig();
                debouncedSave();
            }
        });

        document.querySelector('#configModal #add-envelope-btn').addEventListener('click', () => {
            const newEnvelope = prompt('Enter new envelope name:');
            if (newEnvelope) {
                const existingEnvelopes = getAccountsAndEnvelopes().envelopes;
                if (existingEnvelopes.includes(newEnvelope)) {
                    alert('An envelope with this name already exists.');
                    return;
                }
                envelopeOrderList.innerHTML += `
                    <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                        <span class="drag-handle cursor-move">&#9776;</span>
                        <span class="ml-2 flex-1">${newEnvelope}</span>
                        <button class="delete-item btn btn-danger btn-sm">X</button>
                    </li>
                `;
                updatePaydayConfig();
                debouncedSave();
            }
        });

        accountOrderList.addEventListener('click', (e) => {
            if (e.target.classList.contains('delete-item')) {
                e.target.parentElement.remove();
                updatePaydayConfig();
                debouncedSave();
            }
        });

        envelopeOrderList.addEventListener('click', (e) => {
            if (e.target.classList.contains('delete-item')) {
                e.target.parentElement.remove();
                updatePaydayConfig();
                debouncedSave();
            }
        });

        // Payday Config
        renderPaydayConfig(config.payday.paydays, config.ordering.accountOrder, config.ordering.envelopeOrder);

        paydayConfigForm.addEventListener('click', (e) => {
            if (e.target.classList.contains('remove-payday-btn')) {
                e.target.closest('.border').remove();
                debouncedSave();
            }
        });

        document.querySelector('#configModal #add-payday-btn').addEventListener('click', () => {
            const newPaydayName = prompt('Enter new payday name:');
            if (newPaydayName) {
                const paydays = getPaydayConfig();
                paydays.push({ name: newPaydayName, accounts: [], envelopes: {} });
                const { accounts, envelopes } = getAccountsAndEnvelopes();
                renderPaydayConfig(paydays, accounts, envelopes);
                debouncedSave();
            }
        });

        generalConfigForm.addEventListener('input', () => {
            saveStatus.textContent = 'Editing...';
            saveStatus.className = 'status-editing';
            debouncedSave();
        });

        googleDrivePublishForm.addEventListener('input', () => {
            saveStatus.textContent = 'Editing...';
            saveStatus.className = 'status-editing';
            debouncedSave();
        });
    
        paydayConfigForm.addEventListener('input', () => {
            saveStatus.textContent = 'Editing...';
            saveStatus.className = 'status-editing';
            debouncedSave();
        });
    }
}

export function initConfig(modalContent) {
    modalContent.innerHTML = getConfigHtml();
    saveStatus = document.querySelector('#configModal #save-status');
    loadConfig();
}
