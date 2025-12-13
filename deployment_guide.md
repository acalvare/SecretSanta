# Deploying Secret Santa to Unraid

This guide walks you through deploying the Secret Santa application to your Unraid server using a CI/CD pipeline (GitHub Actions) and Docker Compose.

## Prerequisites

-   A GitHub repository with the Secret Santa code.
-   Access to your Unraid server (SSH or Terminal).
-   "Docker Compose Manager" plugin installed on Unraid (Available in Community Applications).
-   A Cloudflare Tunnel Setup (via Cloudflared container on Unraid).

## 1. Setup GitHub Container Registry (GHCR) Access

The GitHub Action (`.github/workflows/publish.yml`) acts as a full CI/CD pipeline.
1.  It runs unit and integration tests.
2.  **If tests pass**, it builds and pushes Docker images to GHCR (only on `main` branch).

No extra configuration is needed on GitHub side, as it uses the default `GITHUB_TOKEN`.

## 2. Setup Google OAuth (Critical Step)

To allow users to log in, you must configure a Google Cloud Project:

1.  Go to the [Google Cloud Console](https://console.cloud.google.com/).
2.  Create a **New Project**.
3.  Go to **APIs & Services** -> **OAuth consent screen**.
    *   Select **External**.
    *   Fill in App Name ("Secret Santa"), User Support Email, and Developer Contact Info.
    *   Scopes: Add `.../auth/userinfo.email` and `.../auth/userinfo.profile`.
    *   Add Test Users: Add the Google emails of everyone you want to invite (or "Publish" the app to skip this, but be careful with verification).
4.  Go to **Credentials** -> **Create Credentials** -> **OAuth client ID**.
    *   **Application type**: Web application.
    *   **Name**: Secret Santa Unraid.
    *   **Authorized JavaScript origins**: `https://secretsanta.yourdomain.com` (Your actual domain).
    *   **Authorized redirect URIs**: `https://secretsanta.yourdomain.com/auth/google/callback`.
    *   **For Local/IP Access**: If you want to access via IP (e.g., `http://192.168.1.50:8080`), you **MUST** add that URI to both fields as well (e.g., origin: `http://192.168.1.50:8080`, callback: `http://192.168.1.50:8080/auth/google/callback`). Google requires exact matches.
5.  Copy the **Client ID** and **Client Secret** for step 5.

## 3. Trigger the Build

Push your changes to the `main` branch to trigger the build:

```bash
git add .
git commit -m "Add production deployment files"
git push origin main
```
git push origin main
```

## 3.5. Configure GitHub Secrets (For Google Maps)

To ensure the frontend builds with your Google Maps Key:

1.  Go to your GitHub Repository -> **Settings** -> **Secrets and variables** -> **Actions**.
2.  Click **New repository secret**.
3.  **Name**: `VITE_GOOGLE_MAPS_API_KEY`
4.  **Value**: Your Google Maps API Key (starts with `AIza...`).
5.  Click **Add secret**.

## 3.6. Check Build

Go to your GitHub Repository -> **Actions** tab to verify that the "Publish Docker Images" workflow succeeds.

## Test Coverage Assurance
- **Goal**: Reach high confidence by filling testing gaps.
- **Identified Gaps**:
    1.  **Middleware**: `EnsureAuth` is mocked in integration tests but never tested securely in isolation.
    2.  **Voting**: `VoteHandler` lacks edge case coverage (invalid votes, double voting).
- **Plan**:
    1.  Create `internal/middleware/middleware_test.go`.
    2.  Create `internal/handlers/vote_test.go`.

## 3. Prepare Unraid

1.  **Create a folder** on Unraid for the app (e.g., `/mnt/user/appdata/secretsanta`).
2.  **Copy `docker-compose.prod.yaml`** to this folder and rename it to `docker-compose.yaml`.

    You can do this via SMB or creating the file directly via Unraid Terminal:
    ```bash
    mkdir -p /mnt/user/appdata/secretsanta/pgdata
    mkdir -p /mnt/user/appdata/secretsanta/uploads
    nano /mnt/user/appdata/secretsanta/docker-compose.yaml
    # Paste content of docker-compose.prod.yaml here
    ```

## 4. Configure Environment Variables

Create a `.env` file in the same directory (`/mnt/user/appdata/secretsanta/.env`) with your production secrets:

```env
# Database
DB_USER=postgres
DB_PASSWORD=YOUR_SECURE_PASSWORD
DB_NAME=secretsanta

# App Secrets
SESSION_SECRET=GENERATE_A_LONG_RANDOM_STRING
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=https://secretsanta.yourdomain.com/auth/google/callback

# Domain
FRONTEND_URL=https://secretsanta.yourdomain.com

# Ports
FRONTEND_PORT=8080 # Change this if 8080 is taken on Unraid
```

> **Note**: Update `FRONTEND_URL` to the domain you plan to use with Cloudflare.

## 5. Run the Stack

In the Unraid Terminal (or via Docker Compose Manager UI in "Update Stack"):

```bash
cd /mnt/user/appdata/secretsanta
docker compose pull
docker compose up -d
```

Verify that 3 containers are running: `secretsanta-backend`, `secretsanta-frontend`, `secretsanta-db`.

## 6. Configure Cloudflare Tunnel

1.  Open your Cloudflare Tunnel Dashboard (Zero Trust).
2.  Add a **Public Hostname**:
    *   **Subdomain**: `secretsanta` (or whatever you chose)
    *   **Domain**: `yourdomain.com`
    *   **Service**: `http://UNRAID_IP:8080`
3.  Save the hostname.

## 7. Verify

Visit `https://secretsanta.yourdomain.com`. You should see the login page!

## Troubleshooting

-   **Logs**: Run `docker compose logs -f` in the directory to see errors.
-   **Cleaning up old containers**: If you renamed services in `docker-compose.yaml` and can't down the old ones, run `docker ps` to find their IDs, then `docker rm -f <container_id>`.
-   **502 Bad Gateway / Host not found**:
    *   This means the Frontend cannot find the Backend.
    *   **Check Network**: Both containers MUST be on the same **Custom Network** (e.g. `secret-santa-net`). They cannot talk by name on the default "Bridge".
    *   **Check Names**: The backend container MUST be named `secretsanta-backend` exactly.
    *   **Check Backend Status**: Ensure the backend container is actually running and not restarting.
-   **Database**: Ensure the `pgdata` folder is writable.
-   **Google OAuth**: Ensure your Google Console credentials have `https://secretsanta.yourdomain.com` listed in "Authorized JavaScript origins" and "Authorized redirect URIs".

## Alternative: "Add Container" UI (Manual Method)

If you prefer using the native Unraid "Add Container" UI instead of Docker Compose, you must create **three separate containers** and manually link them. This is more complex but possible.

### 1. Create a Custom Network
Open Unraid Terminal:
```bash
docker network create secret-santa-net
```

### 2. Add Database Container
*   **Name**: `secretsanta-db`
*   **Repository**: `postgres:15-alpine`
*   **Network Type**: `Custom: secret-santa-net`
*   **Variables**:
    *   `POSTGRES_USER`: `postgres`
    *   `POSTGRES_PASSWORD`: `secret`
    *   `POSTGRES_DB`: `secretsanta`
*   **Paths**:
    *   `/var/lib/postgresql/data` -> `/mnt/user/appdata/secretsanta/pgdata`

### 3. Add Backend Container
*   **Name**: `secretsanta-backend`
*   **Repository**: `ghcr.io/acalvare/secretsanta-backend:latest`
*   **Network Type**: `Custom: secret-santa-net`
*   **Variables** (Add for each env var):
    *   `PORT`: `8080`
    *   `DB_HOST`: `secretsanta-db`
    *   `DB_USER`, `DB_PASSWORD`, `DB_NAME`: (Same as above)
    *   `FRONTEND_URL`, `GOOGLE_CLIENT_ID`, etc...
*   **Paths**:
    *   `/app/uploads` -> `/mnt/user/appdata/secretsanta/uploads`

### 4. Add Frontend Container
*   **Name**: `secretsanta-frontend`
*   **Repository**: `ghcr.io/acalvare/secretsanta-frontend:latest`
*   **Network Type**: `Custom: secret-santa-net`
*   **Privileged**: No
*   **Ports**:
    *   Container Port `80` -> Host Port `8080` (or your choice)

Once all three are running, point your Cloudflare Tunnel to the **Frontend** host port.
