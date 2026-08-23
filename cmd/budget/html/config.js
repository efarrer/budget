import { fetchData, postData } from './api.js';
import { getConfigHtml } from './config-templates.js';

let saveStatus;
let debounceTimer;

function debounce(func, delay) {
    return function () {
        const context = this;
        const args = arguments;
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => func.apply(context, args), delay);
    }
}

async function saveConfig() {
    saveStatus.textContent = 'Saving...';
    saveStatus.className = 'status-saving';

    const budget = await fetchData('/budget');

    budget.name = document.querySelector('#configModal #appName').value;
    budget.csv_upload_url = document.querySelector('#configModal #csvUploadUrl').value;

    const { accounts, envelopes } = getAccountsAndEnvelopes();
    budget.accountOrder = accounts;
    budget.envelopeOrder = envelopes.map(e => e.name);

    const hasDuplicateAccounts = new Set(budget.accountOrder).size !== budget.accountOrder.length;
    const hasDuplicateEnvelopes = new Set(budget.envelopeOrder).size !== budget.envelopeOrder.length;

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

    budget.paydays = getPaydayConfig();

    const paydayError = validatePaydayConfigs(budget.paydays);
    if (paydayError) {
        alert(paydayError);
        saveStatus.textContent = 'Error!';
        saveStatus.className = 'status-error';
        return;
    }

    // Update accounts and envelopes from the UI, keeping existing balances
    const newAccounts = [];
    for (const accountName of budget.accountOrder) {
        const existingAccount = budget.accounts.find(a => a.name === accountName);
        if (existingAccount) {
            newAccounts.push(existingAccount);
        } else {
            newAccounts.push({ name: accountName, balance: 0 });
        }
    }
    budget.accounts = newAccounts;

    const newEnvelopes = [];
    for (const envInfo of envelopes) {
        const existingEnvelope = budget.envelopes.find(e => e.name === envInfo.name);
        if (existingEnvelope) {
            existingEnvelope.recommendedMaximum = envInfo.recommendedMaximum;
            newEnvelopes.push(existingEnvelope);
        } else {
            newEnvelopes.push({ name: envInfo.name, balance: 0, recommendedMaximum: envInfo.recommendedMaximum });
        }
    }
    budget.envelopes = newEnvelopes;

    try {
        await postData('/save-budget', budget);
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
    const envelopes = [...document.querySelectorAll('#configModal #envelope-order-list li')].map(li => {
        return {
            name: li.querySelector('span:nth-of-type(2)').textContent,
            recommendedMaximum: parseFloat(li.querySelector('.envelope-max').value) || 0
        };
    });
    return { accounts, envelopes };
}

function getPaydayConfig() {
    const paydayForms = document.querySelectorAll('#configModal #payday-config-form > div');
    const paydays = [];
    paydayForms.forEach(form => {
        const type = form.querySelector('.payday-type-select')?.value || 'fixed';
        const payday = {
            name: form.querySelector('.payday-name input').value,
            type,
            accounts: {},
            envelopes: {},
            accountRemainderTarget: form.querySelector('.payday-account-remainder-target')?.value || '',
            envelopeRemainderTarget: form.querySelector('.payday-envelope-remainder-target')?.value || ''
        };
        const accountInputs = form.querySelectorAll('.payday-accounts > div');
        accountInputs.forEach(acc => {
            payday.accounts[acc.querySelector('span').textContent] = parseFloat(acc.querySelector('input').value);
        });
        const envelopeInputs = form.querySelectorAll('.payday-envelopes > div');
        envelopeInputs.forEach(env => {
            payday.envelopes[env.querySelector('span').textContent] = parseFloat(env.querySelector('input').value);
        });
        paydays.push(payday);
    });
    return paydays;
}

// poolSumsTo100 returns whether the nonzero-containing pool sums to exactly 100%
// (within float tolerance). A pool with no nonzero entries is considered unused
// and always passes.
function poolSumsTo100(pool) {
    const values = Object.values(pool);
    const used = values.some(v => v !== 0);
    if (!used) return true;
    const total = values.reduce((sum, v) => sum + v, 0);
    return Math.abs(total - 100) < 0.01;
}

function poolIsUsed(pool) {
    return Object.values(pool).some(v => v !== 0);
}

function validatePaydayConfigs(paydays) {
    for (const payday of paydays) {
        if (payday.type !== 'percentage') continue;
        if (!poolSumsTo100(payday.accounts)) {
            return `Payday "${payday.name}": account percentages must sum to exactly 100%.`;
        }
        if (poolIsUsed(payday.accounts) && !(payday.accountRemainderTarget in payday.accounts)) {
            return `Payday "${payday.name}": select an account remainder target.`;
        }
        if (!poolSumsTo100(payday.envelopes)) {
            return `Payday "${payday.name}": envelope percentages must sum to exactly 100%.`;
        }
        if (poolIsUsed(payday.envelopes) && !(payday.envelopeRemainderTarget in payday.envelopes)) {
            return `Payday "${payday.name}": select an envelope remainder target.`;
        }
    }
    return null;
}

function renderPaydayConfig(paydays, accounts, envelopes) {
    const paydayConfigForm = document.querySelector('#configModal #payday-config-form');
    let paydayHTML = '';
    paydays.forEach((payday, index) => {
        const type = payday.type || 'fixed';
        const isPct = type === 'percentage';
        const unit = isPct ? '%' : '$';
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
                <div class="mb-2">
                    <label class="block text-lg font-semibold text-gray-700">Type</label>
                    <select class="payday-type-select mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2">
                        <option value="fixed" ${!isPct ? 'selected' : ''}>Fixed Amount ($)</option>
                        <option value="percentage" ${isPct ? 'selected' : ''}>Percentage (%)</option>
                    </select>
                </div>
                <div class="mb-2 payday-accounts">
                    <label class="block text-lg font-semibold text-gray-700">Accounts</label>
                    ${accounts.map((accountName, index) => {
            const value = payday.accounts[accountName] || 0;
            const bgColor = index % 2 === 0 ? 'bg-gray-100' : 'bg-gray-200';
            return `
                            <div class="flex items-center mt-1 p-2 rounded-md ${bgColor}">
                                <span class="ml-2 flex-1">${accountName}</span>
                                <input type="number" step="0.01" value="${value}" class="payday-amount-input ml-2 w-24 rounded-md border-gray-300 shadow-sm p-2">
                                <span class="ml-1 text-gray-500">${unit}</span>
                            </div>
                        `;
        }).join('')}
                    ${isPct ? `<div class="payday-accounts-total mt-2 text-sm font-medium"></div>` : ''}
                </div>
                <div class="mb-2 payday-envelopes">
                    <label class="block text-lg font-semibold text-gray-700">Envelopes</label>
                    ${envelopes.map((envelopeName, index) => {
            const value = payday.envelopes[envelopeName] || 0;
            const bgColor = index % 2 === 0 ? 'bg-gray-100' : 'bg-gray-200';
            return `
                            <div class="flex items-center mt-1 p-2 rounded-md ${bgColor}">
                                <span class="ml-2 flex-1">${envelopeName}</span>
                                <input type="number" step="0.01" value="${value}" class="payday-amount-input ml-2 w-24 rounded-md border-gray-300 shadow-sm p-2">
                                <span class="ml-1 text-gray-500">${unit}</span>
                            </div>
                        `;
        }).join('')}
                    ${isPct ? `<div class="payday-envelopes-total mt-2 text-sm font-medium"></div>` : ''}
                </div>
                ${isPct ? `
                <div class="mb-2">
                    <label class="block text-lg font-semibold text-gray-700">Account Remainder Target</label>
                    <select class="payday-account-remainder-target mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2">
                        ${accounts.map(n => `<option value="${n}" ${n === payday.accountRemainderTarget ? 'selected' : ''}>${n}</option>`).join('')}
                    </select>
                </div>
                <div class="mb-2">
                    <label class="block text-lg font-semibold text-gray-700">Envelope Remainder Target</label>
                    <select class="payday-envelope-remainder-target mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2">
                        ${envelopes.map(n => `<option value="${n}" ${n === payday.envelopeRemainderTarget ? 'selected' : ''}>${n}</option>`).join('')}
                    </select>
                </div>
                ` : ''}
            </div>
        `;
    });
    paydayConfigForm.innerHTML = paydayHTML;
    updateAllPaydayPercentTotals();
}

function updateAllPaydayPercentTotals() {
    document.querySelectorAll('#configModal #payday-config-form > div').forEach(card => {
        [['payday-accounts', 'payday-accounts-total'], ['payday-envelopes', 'payday-envelopes-total']].forEach(([groupClass, totalClass]) => {
            const totalEl = card.querySelector(`.${totalClass}`);
            if (!totalEl) return; // fixed-type card, nothing to show
            const inputs = card.querySelectorAll(`.${groupClass} .payday-amount-input`);
            const total = [...inputs].reduce((sum, input) => sum + (parseFloat(input.value) || 0), 0);
            const ok = Math.abs(total - 100) < 0.01;
            totalEl.textContent = `Total: ${total.toFixed(2)}% ${ok ? '✓' : '(must equal 100%)'}`;
            totalEl.className = `${totalClass} mt-2 text-sm font-medium ${ok ? 'text-green-600' : 'text-red-600'}`;
        });
    });
}

function updatePaydayConfig() {
    const paydays = getPaydayConfig();
    const { accounts, envelopes } = getAccountsAndEnvelopes();
    renderPaydayConfig(paydays, accounts, envelopes);
}

async function loadConfig() {
    const budget = await fetchData('/budget');
    if (budget) {
        const generalConfigForm = document.querySelector('#configModal #general-config-form');
        const csvUploadConfigForm = document.querySelector('#configModal #csv-upload-config-form');
        const paydayConfigForm = document.querySelector('#configModal #payday-config-form');
        // General Config
        generalConfigForm.innerHTML = `
            <div class="mb-4">
                <label for="appName" class="block text-sm font-medium text-gray-700">App Name</label>
                <input type="text" id="appName" name="appName" value="${budget.name || ''}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
        `;

        // CSV Upload Config
        csvUploadConfigForm.innerHTML = `
            <div class="mb-4">
                <label for="csvUploadUrl" class="block text-sm font-medium text-gray-700">CSV Upload URL</label>
                <input type="text" id="csvUploadUrl" name="csvUploadUrl" value="${budget.csv_upload_url || ''}" class="mt-1 block w-full rounded-md border-gray-300 shadow-sm p-2 bg-gray-100">
            </div>
        `;

        // Ordering Config
        const accountOrderList = document.querySelector('#configModal #account-order-list');
        const envelopeOrderList = document.querySelector('#configModal #envelope-order-list');

        accountOrderList.innerHTML = '';
        const accountOrder = budget.accountOrder && budget.accountOrder.length > 0
            ? budget.accountOrder
            : (budget.accounts || []).map(a => a.name);

        (accountOrder || []).forEach(account => {
            accountOrderList.innerHTML += `
                <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                    <span class="drag-handle cursor-move">&#9776;</span>
                    <span class="ml-2 flex-1">${account}</span>
                    <button class="delete-item btn btn-danger btn-sm">X</button>
                </li>
            `;
        });

        envelopeOrderList.innerHTML = '';
        const envelopeOrder = budget.envelopeOrder && budget.envelopeOrder.length > 0
            ? budget.envelopeOrder
            : (budget.envelopes || []).map(e => e.name);

        (envelopeOrder || []).forEach(envelopeName => {
            const envelope = budget.envelopes.find(e => e.name === envelopeName);
            const max = envelope ? (envelope.recommendedMaximum || 0) : 0;
            envelopeOrderList.innerHTML += `
                <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                    <span class="drag-handle cursor-move">&#9776;</span>
                    <span class="ml-2 flex-1">${envelopeName}</span>
                    <div class="flex items-center">
                        <label class="text-xs text-gray-500 mr-1">Rec. Max:</label>
                        <input type="number" value="${max}" class="envelope-max w-20 rounded-md border-gray-300 shadow-sm p-1 text-sm">
                    </div>
                    <button class="delete-item btn btn-danger btn-sm ml-2">X</button>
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
                if (existingEnvelopes.map(e => e.name).includes(newEnvelope)) {
                    alert('An envelope with this name already exists.');
                    return;
                }
                envelopeOrderList.innerHTML += `
                    <li class="list-group-item flex items-center p-2 bg-gray-100 rounded-md mt-2">
                        <span class="drag-handle cursor-move">&#9776;</span>
                        <span class="ml-2 flex-1">${newEnvelope}</span>
                        <div class="flex items-center">
                            <label class="text-xs text-gray-500 mr-1">Rec. Max:</label>
                            <input type="number" value="1000" class="envelope-max w-20 rounded-md border-gray-300 shadow-sm p-1 text-sm">
                        </div>
                        <button class="delete-item btn btn-danger btn-sm ml-2">X</button>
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

        envelopeOrderList.addEventListener('input', (e) => {
            if (e.target.classList.contains('envelope-max')) {
                saveStatus.textContent = 'Editing...';
                saveStatus.className = 'status-editing';
                debouncedSave();
            }
        });

        // Payday Config
        renderPaydayConfig(budget.paydays || [], accountOrder, envelopeOrder);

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
                paydays.push({ name: newPaydayName, type: 'fixed', accounts: {}, envelopes: {}, accountRemainderTarget: '', envelopeRemainderTarget: '' });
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

        csvUploadConfigForm.addEventListener('input', () => {
            saveStatus.textContent = 'Editing...';
            saveStatus.className = 'status-editing';
            debouncedSave();
        });

        paydayConfigForm.addEventListener('input', (e) => {
            if (e.target.classList.contains('payday-amount-input')) {
                updateAllPaydayPercentTotals();
            }
            saveStatus.textContent = 'Editing...';
            saveStatus.className = 'status-editing';
            debouncedSave();
        });

        paydayConfigForm.addEventListener('change', (e) => {
            if (e.target.classList.contains('payday-type-select')) {
                updatePaydayConfig();
            }
        });
    }
}

export function initConfig(modalContent) {
    modalContent.innerHTML = getConfigHtml();
    saveStatus = document.querySelector('#configModal #save-status');
    loadConfig();
}
