package main

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>MetaMask Authentication Demo</title>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/ethers/5.7.2/ethers.umd.min.js"></script>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }

        .container {
            max-width: 800px;
            margin: 0 auto;
        }

        .card {
            background: white;
            border-radius: 16px;
            padding: 32px;
            margin-bottom: 24px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
        }

        h1 {
            color: #1a202c;
            margin-bottom: 8px;
            font-size: 32px;
        }

        .subtitle {
            color: #718096;
            margin-bottom: 32px;
            font-size: 16px;
        }

        .header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 32px;
        }

        .wallet-info {
            display: flex;
            align-items: center;
            gap: 12px;
        }

        .status-badge {
            padding: 6px 12px;
            border-radius: 20px;
            font-size: 14px;
            font-weight: 500;
        }

        .status-connected {
            background: #c6f6d5;
            color: #22543d;
        }

        .status-disconnected {
            background: #fed7d7;
            color: #742a2a;
        }

        .address {
            font-family: 'Courier New', monospace;
            background: #edf2f7;
            padding: 8px 16px;
            border-radius: 8px;
            font-size: 14px;
            cursor: pointer;
            transition: background 0.2s;
        }

        .address:hover {
            background: #e2e8f0;
        }

        button {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 8px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            transition: transform 0.2s, box-shadow 0.2s;
        }

        button:hover:not(:disabled) {
            transform: translateY(-2px);
            box-shadow: 0 8px 20px rgba(102, 126, 234, 0.4);
        }

        button:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }

        button.secondary {
            background: #e2e8f0;
            color: #2d3748;
        }

        button.secondary:hover:not(:disabled) {
            background: #cbd5e0;
            box-shadow: 0 8px 20px rgba(0, 0, 0, 0.1);
        }

        .section {
            margin-bottom: 32px;
        }

        .section h2 {
            color: #2d3748;
            margin-bottom: 16px;
            font-size: 20px;
        }

        .hidden {
            display: none !important;
        }

        .info-grid {
            display: grid;
            gap: 16px;
        }

        .info-item {
            background: #f7fafc;
            padding: 16px;
            border-radius: 8px;
            border-left: 4px solid #667eea;
        }

        .info-label {
            color: #718096;
            font-size: 12px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
            margin-bottom: 4px;
        }

        .info-value {
            color: #2d3748;
            font-size: 16px;
            font-weight: 500;
            word-break: break-word;
        }

        .error {
            background: #fff5f5;
            border: 1px solid #fc8181;
            color: #742a2a;
            padding: 16px;
            border-radius: 8px;
            margin-bottom: 16px;
        }

        .success {
            background: #f0fff4;
            border: 1px solid #68d391;
            color: #22543d;
            padding: 16px;
            border-radius: 8px;
            margin-bottom: 16px;
        }

        .loading {
            display: inline-block;
            width: 16px;
            height: 16px;
            border: 3px solid rgba(255,255,255,0.3);
            border-radius: 50%;
            border-top-color: white;
            animation: spin 0.8s linear infinite;
            margin-left: 8px;
        }

        @keyframes spin {
            to { transform: rotate(360deg); }
        }

        .button-group {
            display: flex;
            gap: 12px;
            flex-wrap: wrap;
        }

        code {
            background: #2d3748;
            color: #68d391;
            padding: 2px 6px;
            border-radius: 4px;
            font-family: 'Courier New', monospace;
            font-size: 14px;
        }

        .footer {
            text-align: center;
            color: rgba(255,255,255,0.8);
            margin-top: 32px;
            font-size: 14px;
        }

        .footer a {
            color: white;
            text-decoration: underline;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="card">
            <h1>🦊 MetaMask Authentication</h1>
            <p class="subtitle">Demo application showcasing Web3 signature-based authentication</p>

            <div id="errorMessage" class="error hidden"></div>
            <div id="successMessage" class="success hidden"></div>

            <div class="header">
                <div class="wallet-info">
                    <span id="statusBadge" class="status-badge status-disconnected">Disconnected</span>
                    <div id="addressDisplay" class="address hidden" title="Click to copy"></div>
                </div>
                <div>
                    <button id="logoutBtn" class="secondary hidden">Logout</button>
                </div>
            </div>

            <!-- Login Section -->
            <div id="loginSection" class="section">
                <h2>Connect Your Wallet</h2>
                <p style="color: #718096; margin-bottom: 16px;">
                    Connect your MetaMask wallet and sign a message to authenticate. No gas fees required!
                </p>
                <button id="connectBtn">Connect MetaMask</button>
            </div>

            <!-- Protected Content -->
            <div id="protectedSection" class="section hidden">
                <h2>Protected Content</h2>
                <p style="color: #718096; margin-bottom: 16px;">
                    You're authenticated! Here's some data from protected endpoints:
                </p>

                <div class="button-group" style="margin-bottom: 24px;">
                    <button id="profileBtn">Load Profile</button>
                    <button id="dashboardBtn">Load Dashboard</button>
                </div>

                <div id="protectedData" class="info-grid"></div>
            </div>
        </div>

        <div class="footer">
            Built with ❤️ using <a href="https://github.com/gin-gonic/gin" target="_blank">Gin</a> and
            <a href="https://docs.ethers.io/" target="_blank">Ethers.js</a>
        </div>
    </div>

    <script>
        const API_BASE = window.location.origin;
        let provider, signer, userAddress, jwtToken;

        // DOM Elements
        const connectBtn = document.getElementById('connectBtn');
        const logoutBtn = document.getElementById('logoutBtn');
        const loginSection = document.getElementById('loginSection');
        const protectedSection = document.getElementById('protectedSection');
        const statusBadge = document.getElementById('statusBadge');
        const addressDisplay = document.getElementById('addressDisplay');
        const errorMessage = document.getElementById('errorMessage');
        const successMessage = document.getElementById('successMessage');
        const profileBtn = document.getElementById('profileBtn');
        const dashboardBtn = document.getElementById('dashboardBtn');
        const protectedData = document.getElementById('protectedData');

        // Utility Functions
        function showError(message) {
            errorMessage.textContent = message;
            errorMessage.classList.remove('hidden');
            successMessage.classList.add('hidden');
            setTimeout(() => errorMessage.classList.add('hidden'), 5000);
        }

        function showSuccess(message) {
            successMessage.textContent = message;
            successMessage.classList.remove('hidden');
            errorMessage.classList.add('hidden');
            setTimeout(() => successMessage.classList.add('hidden'), 5000);
        }

        function shortenAddress(address) {
            return address.slice(0, 6) + '...' + address.slice(-4);
        }

        function updateUI(authenticated) {
            if (authenticated) {
                statusBadge.textContent = 'Connected';
                statusBadge.className = 'status-badge status-connected';
                addressDisplay.textContent = shortenAddress(userAddress);
                addressDisplay.classList.remove('hidden');
                logoutBtn.classList.remove('hidden');
                loginSection.classList.add('hidden');
                protectedSection.classList.remove('hidden');
            } else {
                statusBadge.textContent = 'Disconnected';
                statusBadge.className = 'status-badge status-disconnected';
                addressDisplay.classList.add('hidden');
                logoutBtn.classList.add('hidden');
                loginSection.classList.remove('hidden');
                protectedSection.classList.add('hidden');
                protectedData.innerHTML = '';
            }
        }

        function setButtonLoading(button, loading) {
            if (loading) {
                button.disabled = true;
                button.innerHTML += '<span class="loading"></span>';
            } else {
                button.disabled = false;
                const loadingSpan = button.querySelector('.loading');
                if (loadingSpan) loadingSpan.remove();
            }
        }

        // Copy address to clipboard
        addressDisplay.addEventListener('click', async () => {
            try {
                await navigator.clipboard.writeText(userAddress);
                showSuccess('Address copied to clipboard!');
            } catch (err) {
                console.error('Failed to copy:', err);
            }
        });

        // Check for existing session
        window.addEventListener('load', () => {
            jwtToken = localStorage.getItem('jwtToken');
            userAddress = localStorage.getItem('userAddress');

            if (jwtToken && userAddress) {
                updateUI(true);
            }
        });

        // Connect MetaMask
        connectBtn.addEventListener('click', async () => {
            if (!window.ethereum) {
                showError('MetaMask is not installed. Please install MetaMask to continue.');
                return;
            }

            try {
                setButtonLoading(connectBtn, true);

                // Request account access
                provider = new ethers.providers.Web3Provider(window.ethereum);
                await provider.send("eth_requestAccounts", []);
                signer = provider.getSigner();
                userAddress = await signer.getAddress();

                // Step 1: Get challenge from server
                const challengeRes = await fetch(API_BASE + '/auth/challenge', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ address: userAddress })
                });

                if (!challengeRes.ok) {
                    const error = await challengeRes.json();
                    throw new Error(error.error || 'Failed to get challenge');
                }

                const { message } = await challengeRes.json();

                // Step 2: Sign the message with MetaMask
                showSuccess('Please sign the message in MetaMask...');
                const signature = await signer.signMessage(message);

                // Step 3: Verify signature and get JWT
                const verifyRes = await fetch(API_BASE + '/auth/verify', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        address: userAddress,
                        signature: signature
                    })
                });

                if (!verifyRes.ok) {
                    const error = await verifyRes.json();
                    throw new Error(error.error || 'Failed to verify signature');
                }

                const { token } = await verifyRes.json();
                jwtToken = token;

                // Save to localStorage
                localStorage.setItem('jwtToken', token);
                localStorage.setItem('userAddress', userAddress);

                showSuccess('Successfully authenticated!');
                updateUI(true);

            } catch (error) {
                console.error('Authentication error:', error);
                showError(error.message || 'Failed to authenticate');
            } finally {
                setButtonLoading(connectBtn, false);
            }
        });

        // Logout
        logoutBtn.addEventListener('click', () => {
            localStorage.removeItem('jwtToken');
            localStorage.removeItem('userAddress');
            jwtToken = null;
            userAddress = null;
            updateUI(false);
            showSuccess('Logged out successfully');
        });

        // Load Profile
        profileBtn.addEventListener('click', async () => {
            try {
                setButtonLoading(profileBtn, true);

                const res = await fetch(API_BASE + '/api/profile', {
                    headers: {
                        'Authorization': 'Bearer ' + jwtToken
                    }
                });

                if (!res.ok) {
                    if (res.status === 401) {
                        showError('Session expired. Please login again.');
                        logoutBtn.click();
                        return;
                    }
                    throw new Error('Failed to load profile');
                }

                const data = await res.json();
                displayData('Profile Data', data);

            } catch (error) {
                console.error('Profile error:', error);
                showError(error.message);
            } finally {
                setButtonLoading(profileBtn, false);
            }
        });

        // Load Dashboard
        dashboardBtn.addEventListener('click', async () => {
            try {
                setButtonLoading(dashboardBtn, true);

                const res = await fetch(API_BASE + '/api/dashboard', {
                    headers: {
                        'Authorization': 'Bearer ' + jwtToken
                    }
                });

                if (!res.ok) {
                    if (res.status === 401) {
                        showError('Session expired. Please login again.');
                        logoutBtn.click();
                        return;
                    }
                    throw new Error('Failed to load dashboard');
                }

                const data = await res.json();
                displayData('Dashboard Data', data);

            } catch (error) {
                console.error('Dashboard error:', error);
                showError(error.message);
            } finally {
                setButtonLoading(dashboardBtn, false);
            }
        });

        // Display data from API
        function displayData(title, data) {
            protectedData.innerHTML = '<div class="info-item"><div class="info-label">' + title + '</div></div>';

            for (const [key, value] of Object.entries(data)) {
                const item = document.createElement('div');
                item.className = 'info-item';

                const label = document.createElement('div');
                label.className = 'info-label';
                label.textContent = key.replace(/_/g, ' ');

                const valueDiv = document.createElement('div');
                valueDiv.className = 'info-value';

                if (typeof value === 'object') {
                    valueDiv.textContent = JSON.stringify(value, null, 2);
                } else {
                    valueDiv.textContent = value;
                }

                item.appendChild(label);
                item.appendChild(valueDiv);
                protectedData.appendChild(item);
            }
        }
    </script>
</body>
</html>
`
