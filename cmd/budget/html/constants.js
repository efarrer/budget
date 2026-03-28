export const API_ENDPOINTS = {
    SPEND: '/spend',
    TRANSFER: '/transfer',
    DEPOSIT: '/deposit',
    ENVELOPE_TRANSFER: '/envelope-transfer',
    CLEAR_TRANSACTIONS: '/clear-transactions',
    PAYDAY: '/payday',
    ALL_CONFIGS: '/all-configs',
    GENERAL_CONFIG: '/general-config',
    TRANSACTIONS: '/transactions'
};

export const MODAL_IDS = {
    SPEND: 'spendModal',
    TRANSFER: 'transferModal',
    DEPOSIT: 'depositModal',
    ENVELOPE_TRANSFER: 'envelopeTransferModal',
    ROLLBACK: 'rollbackModal',
    STATS: 'statsModal'
};

export const FORM_IDS = {
    SPEND: '#modalSpendForm',
    TRANSFER: '#modalTransferForm',
    DEPOSIT: '#modalDepositForm',
    ENVELOPE_TRANSFER: '#modalEnvelopeTransferForm'
};

export const FIELD_MAPPINGS = {
    SPEND: {
        envelope: '#modal-spend-envelope-hidden',
        amount: '#modal-spend-amount',
        notes: '#modal-spend-notes'
    },
    TRANSFER: {
        source: '#modal-transfer-source-hidden',
        dest: '#modal-transfer-dest',
        amount: '#modal-transfer-amount',
        notes: '#modal-transfer-notes'
    },
    DEPOSIT: {
        toAccount: '#modal-deposit-to-account',
        toEnvelope: '#modal-deposit-to-envelope',
        amount: '#modal-deposit-amount',
        notes: '#modal-deposit-notes'
    },
    ENVELOPE_TRANSFER: {
        source: '#modal-envelope-transfer-source',
        dest: '#modal-envelope-transfer-dest',
        amount: '#modal-envelope-transfer-amount',
        notes: '#modal-envelope-transfer-notes'
    }
};