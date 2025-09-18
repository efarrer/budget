import { fetchData, postData, getGeneralConfig } from './api.js';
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




document.addEventListener('DOMContentLoaded', () => {
    updateUI();
    initModals();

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
            updateUI();
            clearTransferForm();
        });
    });

    document.querySelector(FORM_IDS.DEPOSIT).addEventListener('submit', (e) => {
        e.preventDefault();
        const data = {
            to_account: document.querySelector(FIELD_MAPPINGS.DEPOSIT.toAccount).value,
            to_envelope: document.querySelector(FIELD_MAPPINGS.DEPOSIT.toEnvelope).value,
            amount: parseFloat(document.querySelector(FIELD_MAPPINGS.DEPOSIT.amount).value),
            notes: document.querySelector(FIELD_MAPPINGS.DEPOSIT.notes).value
        };
        postData(API_ENDPOINTS.DEPOSIT, data).then(() => {
            hideModal(MODAL_IDS.DEPOSIT);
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
        initConfig(configModalContent);
    }

    function closeConfigModal() {
        configModal.classList.add('hidden');
        updateUI();
    }

    configBtn.addEventListener('click', openConfigModal);
    closeConfigModalBtn.addEventListener('click', closeConfigModal);
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && !configModal.classList.contains('hidden')) {
            closeConfigModal();
        }
    });

    async function updateUI() {
        const [budget, ordering, config] = await Promise.all([fetchData('/budget'), fetchData('/orders'), getGeneralConfig()]);
        if (!budget || !ordering) return;
    
        if (config && config.name) {
            document.getElementById('app-title').textContent = config.name;
            document.title = config.name;
        }

        const accountsContainer = document.querySelector('#accounts-container');
        accountsContainer.innerHTML = '';
        const accountOrder = ordering.accountOrder || [];
        for (const account of accountOrder) {
            if (budget.accounts[account] !== undefined) {
                accountsContainer.innerHTML += `
                <div class="card p-4 bg-blue-100 cursor-pointer" data-account-name="${account}">
                    <h4 class="text-lg font-medium text-gray-700">${account}</h4>
                    <p class="text-3xl font-bold text-blue-800">${budget.accounts[account].toFixed(2)}</p>
                </div>
            `;
            }
        }
    
        const envelopesContainer = document.querySelector('#envelopes-container');
        envelopesContainer.innerHTML = '';
        const envelopeOrder = ordering.envelopeOrder || [];
        for (const envelope of envelopeOrder) {
            if (budget.envelopes[envelope] !== undefined) {
                envelopesContainer.innerHTML += `
                <div class="card p-4 bg-green-100 cursor-pointer" data-envelope-name="${envelope}">
                    <h4 class="text-sm font-medium text-gray-700">${envelope}</h4>
                    <p class="text-lg font-bold text-green-800">${budget.envelopes[envelope].toFixed(2)}</p>
                </div>
            `;
            }
        }
    
        const transactions = await fetchData('/transactions');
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

        fetchData(API_ENDPOINTS.ALL_CONFIGS).then(config => {
            if (config && config.payday && config.payday.paydays) {
                const paydayButtonsContainer = document.querySelector('#payday-buttons-container');
                paydayButtonsContainer.innerHTML = '';
                config.payday.paydays.forEach(payday => {
                    const button = document.createElement('div');
                    button.className = 'card flex flex-col items-center text-center';
                    button.innerHTML = `
                        <h3 class="text-xl font-semibold mb-4">${payday.name}</h3>
                        <p class="text-gray-600 mb-4">Run ${payday.name} payday</p>
                        <button class="btn bg-green-200 text-gray-700 hover:bg-green-300 shadow-md rounded-full w-full" data-payday-name="${payday.name}">Run Payday</button>
                    `;
                    paydayButtonsContainer.appendChild(button);
                });
    
                paydayButtonsContainer.addEventListener('click', (e) => {
                    const button = e.target.closest('button');
                    if (button && button.dataset.paydayName) {
                        const paydayName = button.dataset.paydayName;
                        showConfirmationModal(`Are you sure you want to run the "${paydayName}" payday?`, () => {
                            postData(API_ENDPOINTS.PAYDAY, { name: paydayName }).then(() => {
                                updateUI();
                            });
                        });
                    }
                });
            }
        });
    }
});