import { fetchData, postData, getBudget } from './api.js';
import {
    openSpendModalForEnvelope,
    openTransferModalForAccount,
    openDepositModal,
    openEnvelopeTransferModal,
    openRollbackModal,
    handleRollback,
    showConfirmationModal,
    handleConfirmation,
    closeConfirmationModal,
    hideModal,
    clearSpendForm,
    clearTransferForm,
    clearDepositForm,
    clearEnvelopeTransferForm,
    initModals
} from './ui.js';
import { API_ENDPOINTS, MODAL_IDS, FORM_IDS, FIELD_MAPPINGS } from './constants.js';
import { initConfig } from './config.js';
import { initStats } from './stats.js';

let cachedBudget = null; // To store the fetched budget data

document.addEventListener('DOMContentLoaded', () => {
    updateUI();
    initModals(() => {
        cachedBudget = null; // Clear cache after update
        updateUI();
    });

    document.querySelector('#accounts-container').addEventListener('click', (e) => {
        const accountCard = e.target.closest('.card');
        if (accountCard) {
            openTransferModalForAccount(accountCard.dataset.accountName);
        }
    });

    document.querySelector('#envelopes-container').addEventListener('click', (e) => {
        const envelopeCard = e.target.closest('.card');
        if (envelopeCard) {
            openSpendModalForEnvelope(envelopeCard.dataset.envelopeName);
        }
    });

    document.querySelector(FORM_IDS.SPEND).addEventListener('submit', (e) => {
        e.preventDefault();
        const data = {
            envelope: document.querySelector(FIELD_MAPPINGS.SPEND.envelope).value,
            amount: parseFloat(document.querySelector(FIELD_MAPPINGS.SPEND.amount).value),
            notes: document.querySelector(FIELD_MAPPINGS.SPEND.notes).value
        };
        postData(API_ENDPOINTS.SPEND, data).then(() => {
            hideModal(MODAL_IDS.SPEND);
            cachedBudget = null; // Clear cache after update
            updateUI();
            clearSpendForm();
        });
    });

    document.querySelector(FORM_IDS.TRANSFER).addEventListener('submit', (e) => {
        e.preventDefault();
        const data = {
            source: document.querySelector(FIELD_MAPPINGS.TRANSFER.source).value,
            destination: document.querySelector(FIELD_MAPPINGS.TRANSFER.dest).value,
            amount: parseFloat(document.querySelector(FIELD_MAPPINGS.TRANSFER.amount).value),
            notes: document.querySelector(FIELD_MAPPINGS.TRANSFER.notes).value
        };
        postData(API_ENDPOINTS.TRANSFER, data).then(() => {
            hideModal(MODAL_IDS.TRANSFER);
            cachedBudget = null; // Clear cache after update
            updateUI();
            clearTransferForm();
        });
    });

    document.querySelector(FORM_IDS.DEPOSIT).addEventListener('submit', (e) => {
        e.preventDefault();
        const data = {
            toAccount: document.querySelector(FIELD_MAPPINGS.DEPOSIT.toAccount).value,
            toEnvelope: document.querySelector(FIELD_MAPPINGS.DEPOSIT.toEnvelope).value,
            amount: parseFloat(document.querySelector(FIELD_MAPPINGS.DEPOSIT.amount).value),
            notes: document.querySelector(FIELD_MAPPINGS.DEPOSIT.notes).value
        };
        postData(API_ENDPOINTS.DEPOSIT, data).then(() => {
            hideModal(MODAL_IDS.DEPOSIT);
            cachedBudget = null; // Clear cache after update
            updateUI();
            clearDepositForm();
        });
    });

    document.querySelector(FORM_IDS.ENVELOPE_TRANSFER).addEventListener('submit', (e) => {
        e.preventDefault();
        const data = {
            source: document.querySelector(FIELD_MAPPINGS.ENVELOPE_TRANSFER.source).value,
            destination: document.querySelector(FIELD_MAPPINGS.ENVELOPE_TRANSFER.dest).value,
            amount: parseFloat(document.querySelector(FIELD_MAPPINGS.ENVELOPE_TRANSFER.amount).value),
            notes: document.querySelector(FIELD_MAPPINGS.ENVELOPE_TRANSFER.notes).value
        };
        postData(API_ENDPOINTS.ENVELOPE_TRANSFER, data).then(() => {
            hideModal(MODAL_IDS.ENVELOPE_TRANSFER);
            cachedBudget = null; // Clear cache after update
            updateUI();
            clearEnvelopeTransferForm();
        });
    });

    document.querySelector('#deposit-btn').addEventListener('click', openDepositModal);
    document.querySelector('#envelope-transfer-btn').addEventListener('click', openEnvelopeTransferModal);
    document.querySelector('#rollback-btn').addEventListener('click', openRollbackModal);
    document.querySelector('#rollback-transactions-log').addEventListener('click', handleRollback);

    document.querySelector('#confirmYesBtn').addEventListener('click', handleConfirmation);
    document.querySelector('#confirmNoBtn').addEventListener('click', closeConfirmationModal);

    // Config Modal
    const configBtn = document.querySelector('#config-btn');
    const configModal = document.querySelector('#configModal');
    const closeConfigModalBtn = document.querySelector('#closeConfigModal');
    const configModalContent = document.querySelector('#config-modal-content');

    async function openConfigModal() {
        configModal.classList.remove('hidden');
        cachedBudget = null; // Clear cache before opening config to ensure latest is loaded
        initConfig(configModalContent);
    }

    function closeConfigModal() {
        configModal.classList.add('hidden');
        updateUI();
    }

    configBtn.addEventListener('click', openConfigModal);
    closeConfigModalBtn.addEventListener('click', closeConfigModal);

    // Stats Modal
    const statsBtn = document.querySelector('#stats-btn');
    const statsModal = document.querySelector('#' + MODAL_IDS.STATS);
    const closeStatsModalBtn = document.querySelector('#closeStatsModal');

    async function openStatsModal() {
        statsModal.classList.remove('hidden');
        initStats();
    }

    function closeStatsModal() {
        statsModal.classList.add('hidden');
    }

    statsBtn.addEventListener('click', openStatsModal);
    closeStatsModalBtn.addEventListener('click', closeStatsModal);

    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && !configModal.classList.contains('hidden')) {
            closeConfigModal();
        }
        if (e.key === 'Escape' && !statsModal.classList.contains('hidden')) {
            closeStatsModal();
        }
    });

    async function updateUI() {
        // Fetch budget data if not cached
        if (!cachedBudget) {
            cachedBudget = await getBudget();
            if (!cachedBudget) {
                console.error("Failed to fetch budget data.");
                return;
            }
        }
        console.log("cachedBudget:", cachedBudget);
    
        if (cachedBudget && cachedBudget.name) {
            document.getElementById('app-title').textContent = cachedBudget.name;
            document.title = cachedBudget.name;
        }

        const accountsContainer = document.querySelector('#accounts-container');
        accountsContainer.innerHTML = '';
                const accountOrder = cachedBudget.accountOrder && cachedBudget.accountOrder.length > 0
            ? cachedBudget.accountOrder
            : cachedBudget.accounts.map(a => a.name);
        console.log("accountOrder:", accountOrder);
        console.log("cachedBudget.accounts:", cachedBudget.accounts);
        for (const accountName of accountOrder) {
            const account = cachedBudget.accounts.find(acc => acc.name === accountName);
            if (account) {
                accountsContainer.innerHTML += `
                <div class="card p-4 bg-blue-100 cursor-pointer" data-account-name="${account.name}">
                    <h4 class="text-lg font-medium text-gray-700">${account.name}</h4>
                    <p class="text-3xl font-bold text-blue-800">${account.balance.toFixed(2)}</p>
                </div>
            `;
            } else {
                console.warn(`Account '${accountName}' found in accountOrder but not in cachedBudget.accounts.`);
            }
        }
    
        const envelopesContainer = document.querySelector('#envelopes-container');
        envelopesContainer.innerHTML = '';
                const envelopeOrder = cachedBudget.envelopeOrder && cachedBudget.envelopeOrder.length > 0
            ? cachedBudget.envelopeOrder
            : cachedBudget.envelopes.map(e => e.name);
        console.log("envelopeOrder:", envelopeOrder);
        console.log("cachedBudget.envelopes:", cachedBudget.envelopes);
        for (const envelopeName of envelopeOrder) {
            const envelope = cachedBudget.envelopes.find(env => env.name === envelopeName);
            if (envelope) {
                envelopesContainer.innerHTML += `
                <div class="card p-4 bg-green-100 cursor-pointer text-center" data-envelope-name="${envelope.name}">
                    <h4 class="text-sm font-medium text-gray-700">${envelope.name}</h4>
                    <p class="text-xs text-gray-500 mt-1">Max: ${envelope.recommendedMaximum.toFixed(2)}</p>
                    <p class="text-lg font-bold text-green-800">${envelope.balance.toFixed(2)}</p>
                </div>
            `;
            } else {
                console.warn(`Envelope '${envelopeName}' found in envelopeOrder but not in cachedBudget.envelopes.`);
            }
        }
    
        const transactions = await fetchData(API_ENDPOINTS.TRANSACTIONS);
        if (transactions) {
            const logBody = document.querySelector('#transactions-log');
            logBody.innerHTML = '';
            transactions.reverse().forEach(tx => {
                const date = new Date(tx.date).toLocaleString();
                const amount = tx.amount.toFixed(2);
                const amountColor = tx.type === 'Spending' ? 'text-red-600' : 'text-green-600';
                const description = tx.description || `${tx.type}`;
                const notes = tx.notes || '';
                
                logBody.innerHTML += `
                    <tr class="border-b last:border-0">
                        <td class="py-2 px-4 text-sm text-gray-600">${date}</td>
                        <td class="py-2 px-4 text-sm text-gray-600">${tx.type}</td>
                        <td class="py-2 px-4 text-sm text-gray-600">${description}</td>
                        <td class="py-2 px-4 text-sm font-semibold ${amountColor}">${amount}</td>
                        <td class="py-2 px-4 text-sm text-gray-600">${notes}</td>
                    </tr>
                `;
            });
        }
    
        if (cachedBudget && cachedBudget.paydays) {
            const paydayButtonsContainer = document.querySelector('#payday-buttons-container');
            paydayButtonsContainer.innerHTML = '';
            cachedBudget.paydays.forEach(payday => {
                const button = document.createElement('div');
                button.className = 'card flex flex-col items-center text-center';
                button.innerHTML = `
                    <h3 class="text-xl font-semibold mb-4">${payday.name}</h3>
                    <p class="text-gray-600 mb-4">Run ${payday.name} payday</p>
                    <button class="btn bg-green-200 text-gray-700 hover:bg-green-300 shadow-md rounded-full w-full"
                            data-payday-name="${payday.name}"
                            data-payday-type="${payday.type || 'fixed'}">Run Payday</button>
                `;
                paydayButtonsContainer.appendChild(button);
            });

            paydayButtonsContainer.addEventListener('click', (e) => {
                const button = e.target.closest('button');
                if (button && button.dataset.paydayName) {
                    const paydayName = button.dataset.paydayName;
                    const paydayType = button.dataset.paydayType || 'fixed';

                    if (paydayType === 'percentage') {
                        const amountStr = prompt(`Enter the amount to run "${paydayName}" payday with:`);
                        if (amountStr === null) return; // user cancelled
                        const amount = parseFloat(amountStr);
                        if (isNaN(amount) || amount <= 0) {
                            alert('Please enter a valid positive amount.');
                            return;
                        }
                        postData(API_ENDPOINTS.PAYDAY, { name: paydayName, amount }).then(() => {
                            cachedBudget = null; // Clear cache after update
                            updateUI();
                        });
                    } else {
                        showConfirmationModal(`Are you sure you want to run the "${paydayName}" payday?`, () => {
                            postData(API_ENDPOINTS.PAYDAY, { name: paydayName }).then(() => {
                                cachedBudget = null; // Clear cache after update
                                updateUI();
                            });
                        });
                    }
                }
            });
        }
    }
});
