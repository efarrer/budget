import { fetchData, postData } from './api.js';

let confirmCallback = null;

function showModal(modalId) {
    document.querySelector("#" + modalId).classList.remove('hidden');
}

export function hideModal(modalId) {
    document.querySelector("#" + modalId).classList.add('hidden');
}



export function openSpendModalForEnvelope(envelopeName) {
    const modalSpendAmountInput = document.querySelector('#modal-spend-amount');
    document.querySelector('#modal-spend-envelope-hidden').value = envelopeName;
    modalSpendAmountInput.value = '';
    showModal('spendModal');
    modalSpendAmountInput.focus();
}

export async function openTransferModalForAccount(accountName) {
    const modalTransferAmountInput = document.querySelector('#modal-transfer-amount');
    document.querySelector('#modal-transfer-source-hidden').value = accountName;
    document.querySelector('#modal-transfer-source-display').textContent = accountName;
    modalTransferAmountInput.value = '';

    const modalTransferDestSelect = document.querySelector('#modal-transfer-dest');
    modalTransferDestSelect.innerHTML = '';
    const ordering = await fetchData('/orders');
    if (!ordering) return;
    const accountOrder = ordering.accountOrder || [];
    accountOrder.forEach(account => {
        if (account !== accountName) {
            const option = document.createElement('option');
            option.value = account;
            option.textContent = account;
            modalTransferDestSelect.appendChild(option);
        }
    });
    
    showModal('transferModal');
    modalTransferAmountInput.focus();
}

export async function openDepositModal() {
    const modalDepositAmountInput = document.querySelector('#modal-deposit-amount');
    modalDepositAmountInput.value = '';

    const [budget, ordering] = await Promise.all([fetchData('/budget'), fetchData('/orders')]);
    if (!budget || !ordering) return;

    const modalDepositToAccountSelect = document.querySelector('#modal-deposit-to-account');
    modalDepositToAccountSelect.innerHTML = '';
    const accountOrder = ordering.accountOrder || [];
    for (const account of accountOrder) {
        if (budget.accounts[account] !== undefined) {
            const option = document.createElement('option');
            option.value = account;
            option.textContent = account;
            modalDepositToAccountSelect.appendChild(option);
        }
    }

    const modalDepositToEnvelopeSelect = document.querySelector('#modal-deposit-to-envelope');
    modalDepositToEnvelopeSelect.innerHTML = '';
    const envelopeOrder = ordering.envelopeOrder || [];
    for (const envelope of envelopeOrder) {
        if (budget.envelopes[envelope] !== undefined) {
            const option = document.createElement('option');
            option.value = envelope;
            option.textContent = envelope;
            modalDepositToEnvelopeSelect.appendChild(option);
        }
    }

    showModal('depositModal');
    modalDepositAmountInput.focus();
}

export function showConfirmationModal(message, callback) {
    document.querySelector('#confirmationMessage').textContent = message;
    confirmCallback = callback;
    showModal('confirmationModal');
}

export function handleConfirmation() {
    hideModal('confirmationModal');
    if (confirmCallback) {
        confirmCallback();
        confirmCallback = null;
    }
}

export function closeConfirmationModal() {
    hideModal('confirmationModal');
    confirmCallback = null;
}

export function clearSpendForm() {
    document.querySelector('#modal-spend-amount').value = '';
    document.querySelector('#modal-spend-notes').value = '';
}

export function clearTransferForm() {
    document.querySelector('#modal-transfer-amount').value = '';
    document.querySelector('#modal-transfer-notes').value = '';
    const modalTransferDestSelect = document.querySelector('#modal-transfer-dest');
    if (modalTransferDestSelect.options.length > 0) {
        modalTransferDestSelect.selectedIndex = 0;
    }
}

export function clearDepositForm() {
    document.querySelector('#modal-deposit-to-account').selectedIndex = 0;
    document.querySelector('#modal-deposit-to-envelope').selectedIndex = 0;
    document.querySelector('#modal-deposit-amount').value = '';
    document.querySelector('#modal-deposit-notes').value = '';
}

export async function openEnvelopeTransferModal() {
    const modalEnvelopeTransferAmountInput = document.querySelector('#modal-envelope-transfer-amount');
    modalEnvelopeTransferAmountInput.value = '';

    const [budget, ordering] = await Promise.all([fetchData('/budget'), fetchData('/orders')]);
    if (!budget || !ordering) return;

    const modalEnvelopeTransferSourceSelect = document.querySelector('#modal-envelope-transfer-source');
    const modalEnvelopeTransferDestSelect = document.querySelector('#modal-envelope-transfer-dest');
    modalEnvelopeTransferSourceSelect.innerHTML = '';
    modalEnvelopeTransferDestSelect.innerHTML = '';
    const envelopeOrder = ordering.envelopeOrder || [];
    for (const envelope of envelopeOrder) {
        if (budget.envelopes[envelope] !== undefined) {
            const option1 = document.createElement('option');
            option1.value = envelope;
            option1.textContent = envelope;
            modalEnvelopeTransferSourceSelect.appendChild(option1);

            const option2 = document.createElement('option');
            option2.value = envelope;
            option2.textContent = envelope;
            modalEnvelopeTransferDestSelect.appendChild(option2);
        }
    }

    showModal('envelopeTransferModal');
    modalEnvelopeTransferAmountInput.focus();
}

export function clearEnvelopeTransferForm() {
    document.querySelector('#modal-envelope-transfer-source').selectedIndex = 0;
    document.querySelector('#modal-envelope-transfer-dest').selectedIndex = 0;
    document.querySelector('#modal-envelope-transfer-amount').value = '';
    document.querySelector('#modal-envelope-transfer-notes').value = '';
}

export async function openRollbackModal() {
    const logBody = document.querySelector('#rollback-transactions-log');
    logBody.innerHTML = '';

    const transactions = await fetchData('/transactions');
    if (transactions) {
        transactions.reverse().forEach(tx => {
            const date = new Date(tx.date).toLocaleString();
            const amount = tx.amount.toFixed(2);
            const amountColor = tx.type === 'Spending' ? 'text-red-600' : 'text-green-600';
            const description = tx.description || `${tx.type}`;
            const notes = tx.notes || '';

            const row = document.createElement('tr');
            row.classList.add('border-b');
            row.innerHTML = `
                <td class="py-2 px-4 text-sm text-gray-600">${date}</td>
                <td class="py-2 px-4 text-sm text-gray-600">${tx.type}</td>
                <td class="py-2 px-4 text-sm text-gray-600">${description}</td>
                <td class="py-2 px-4 text-sm font-semibold ${amountColor}">${amount}</td>
                <td class="py-2 px-4 text-sm text-gray-600">${notes}</td>
            `;
            logBody.appendChild(row);

            const buttonRow = document.createElement('tr');
            buttonRow.classList.add('border-b', 'last:border-0');
            buttonRow.innerHTML = `
                <td colspan="5" class="py-2 px-4 text-sm text-gray-600 text-center">
                    <button class="btn bg-blue-500 text-white hover:bg-blue-700 shadow-md rounded-lg p-2" data-tx-id="${tx.id}">Rollback to here</button>
                </td>
            `;
            logBody.appendChild(buttonRow);
        });
    }

    showModal('rollbackModal');
}

export function handleRollback(event) {
    if (event.target.tagName === 'BUTTON' && event.target.dataset.txId) {
        const txId = event.target.dataset.txId;
        showConfirmationModal(`Are you sure you want to rollback to this transaction? This will revert all account and envelope totals.`, () => {
            postData('/rollback', { transaction_id: txId }).then(() => {
                hideModal('rollbackModal');
                window.location.reload();
            });
        });
    }
}

export function initModals() {
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
            if (!document.querySelector('#confirmationModal').classList.contains('hidden')) {
                return;
            }
            const modals = ['transferModal', 'spendModal', 'depositModal', 'envelopeTransferModal', 'rollbackModal'];
            modals.forEach(modalId => {
                if (!document.querySelector('#' + modalId).classList.contains('hidden')) {
                    hideModal(modalId);
                }
            });
        }
    });

    document.querySelector('#closeTransferModal').addEventListener('click', () => hideModal('transferModal'));
    document.querySelector('#closeSpendModal').addEventListener('click', () => hideModal('spendModal'));
    document.querySelector('#closeDepositModal').addEventListener('click', () => hideModal('depositModal'));
    document.querySelector('#closeEnvelopeTransferModal').addEventListener('click', () => hideModal('envelopeTransferModal'));
    document.querySelector('#closeRollbackModal').addEventListener('click', () => hideModal('rollbackModal'));
    document.querySelector('#closeConfirmationModal').addEventListener('click', closeConfirmationModal);
}
