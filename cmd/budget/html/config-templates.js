export function getConfigHtml() {
    return `
    <div class="w-full max-w-6xl mx-auto p-4 bg-white rounded-lg">
        <h1 class="text-4xl font-bold text-gray-900 mb-8">Configuration <span id="save-status"></span></h1>
        <div id="general" class="mb-8">
            <h2 class="text-2xl font-semibold mb-4">General Configuration</h2>
            <form id="general-config-form">
                <!-- General config form fields will be here -->
            </form>
        </div>

        <hr class="my-8">

        <div id="google-drive-publish" class="mb-8">
            <h2 class="text-2xl font-semibold mb-4">Google Drive Publishing</h2>
            <form id="google-drive-publish-form">
                <!-- Google Drive Publishing form fields will be here -->
            </form>
        </div>

        <hr class="my-8">

        <div id="ordering" class="mb-8">
            <h2 class="text-2xl font-semibold mb-4">Account and Envelope Configuration</h2>
            <div class="grid grid-cols-2 gap-8">
                <div>
                    <h3 class="text-xl font-semibold mb-2">Accounts</h3>
                    <ul id="account-order-list" class="list-group"></ul>
                    <button id="add-account-btn" class="btn btn-secondary mt-2">Add Account</button>
                </div>
                <div>
                    <h3 class="text-xl font-semibold mb-2">Envelopes</h3>
                    <ul id="envelope-order-list" class="list-group"></ul>
                    <button id="add-envelope-btn" class="btn btn-secondary mt-2">Add Envelope</button>
                </div>
            </div>
        </div>

        <hr class="my-8">

        <div id="payday">
            <h2 class="text-2xl font-semibold mb-4">Payday Configuration</h2>
            <p class="mb-4 text-gray-600">Add new Accounts and Envelopes on the "Accounts and Envelopes" page.</p>
            <form id="payday-config-form">
                <!-- Payday config form fields will be here -->
            </form>
            <button id="add-payday-btn" class="btn btn-secondary mt-2">Add Payday</button>
        </div>
    </div>
    `;
}
