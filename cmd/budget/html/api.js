const API_BASE = window.location.origin + '/api';

// Helper to fetch data and handle errors
export async function fetchData(endpoint) {
    try {
        const response = await fetch(`${API_BASE}${endpoint}`);
        if (!response.ok) {
            const errorText = await response.text();
            throw new Error(`API Error: ${response.status} - ${errorText}`);
        }
        return await response.json();
    } catch (error) {
        console.error('Fetch error:', error);
        alert('Error: ' + error.message);
        return null;
    }
}

export async function getGeneralConfig() {
    return await fetchData('/general-config');
}

// Helper to post data and handle errors
export async function postData(endpoint, data) {
    try {
        const response = await fetch(`${API_BASE}${endpoint}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        if (!response.ok) {
            const errorText = await response.text();
            throw new Error(`API Error: ${response.status} - ${errorText}`);
        }
        return response;
    } catch (error) {
        console.error('Post error:', error);
        alert('Error: ' + error.message);
        throw error;
    }
}
