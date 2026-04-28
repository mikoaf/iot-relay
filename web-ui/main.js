// State management
let piAddress = localStorage.getItem('pi-address') || 'http://localhost:3000';
let isConnected = false;

// DOM Elements
const stateToggle = document.getElementById('state-toggle');
const stateLabel = document.getElementById('state-label');
const statusIndicator = document.getElementById('status-indicator');
const statusText = document.getElementById('status-text');
const lastUpdated = document.getElementById('last-updated');
const connectionBadge = document.getElementById('connection-status');
const connectionText = connectionBadge.querySelector('.status-text');
const piAddressInput = document.getElementById('pi-address');
const saveSettingsBtn = document.getElementById('save-settings');

// Initialize
piAddressInput.value = piAddress;

// Functions
async function updateState(state) {
    try {
        const response = await fetch(`${piAddress}/api/v1/state`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ state })
        });
        
        if (response.ok) {
            stateLabel.textContent = state ? 'ON' : 'OFF';
            stateLabel.style.color = state ? 'var(--success)' : 'inherit';
        } else {
            console.error('Failed to update state');
            // Revert toggle if failed
            stateToggle.checked = !state;
        }
    } catch (error) {
        console.error('Error updating state:', error);
        stateToggle.checked = !state;
        setConnectionStatus(false);
    }
}

async function getStatus() {
    try {
        const response = await fetch(`${piAddress}/api/v1/status`);
        if (response.ok) {
            const data = await response.json();
            updateStatusUI(data.status);
            setConnectionStatus(true);
        } else {
            setConnectionStatus(false);
        }
    } catch (error) {
        console.error('Error getting status:', error);
        setConnectionStatus(false);
    }
}

function updateStatusUI(status) {
    if (status) {
        statusIndicator.classList.add('active');
        statusText.textContent = 'ACTIVE';
        statusText.style.color = 'var(--success)';
    } else {
        statusIndicator.classList.remove('active');
        statusText.textContent = 'INACTIVE';
        statusText.style.color = 'var(--text-dim)';
    }
    lastUpdated.textContent = new Date().toLocaleTimeString();
}

function setConnectionStatus(connected) {
    isConnected = connected;
    if (connected) {
        connectionBadge.classList.add('connected');
        connectionText.textContent = 'Connected to Pi';
    } else {
        connectionBadge.classList.remove('connected');
        connectionText.textContent = 'Disconnected';
    }
}

// Event Listeners
stateToggle.addEventListener('change', (e) => {
    updateState(e.target.checked);
});

saveSettingsBtn.addEventListener('click', () => {
    let newAddress = piAddressInput.value.trim();
    if (!newAddress.startsWith('http')) {
        newAddress = 'http://' + newAddress;
    }
    piAddress = newAddress;
    piAddressInput.value = piAddress;
    localStorage.setItem('pi-address', piAddress);
    
    // Test connection
    getStatus();
    
    // Show feedback
    const originalText = saveSettingsBtn.textContent;
    saveSettingsBtn.textContent = 'Saved!';
    saveSettingsBtn.style.background = 'var(--success)';
    setTimeout(() => {
        saveSettingsBtn.textContent = originalText;
        saveSettingsBtn.style.background = '';
    }, 2000);
});

// Auto-polling
setInterval(getStatus, 2000);

// Initial check
getStatus();
