# Deploying Secret Santa to Unraid

This guide walks you through deploying the Secret Santa application to your Unraid server using a CI/CD pipeline (GitHub Actions) and Docker Compose.

## Prerequisites

-   A GitHub repository with the Secret Santa code.
-   Access to your Unraid server (SSH or Terminal).
-   "Docker Compose Manager" plugin installed on Unraid (Available in Community Applications).
-   A Cloudflare Tunnel Setup (via Cloudflared container on Unraid).

## 1. Setup GitHub Container Registry (GHCR) Access

The GitHub Action (`.github/workflows/publish.yml`) automatically builds and pushes Docker images to GHCR when you push to `main`.

No extra configuration is needed on GitHub side, as it uses the default `GITHUB_TOKEN`.

## 2. Trigger the Build

Push your changes to the `main` branch to trigger the build:

```bash
git add .
git commit -m "Add production deployment files"
git push origin main
```

Go to your GitHub Repository -> **Actions** tab to verify that the "Publish Docker Images" workflow succeeds.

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
```

> **Note**: Update `FRONTEND_URL` to the domain you plan to use with Cloudflare.

## 5. Run the Stack

In the Unraid Terminal (or via Docker Compose Manager UI in "Update Stack"):

```bash
cd /mnt/user/appdata/secretsanta
docker compose pull
docker compose up -d
```

Verify that 3 containers are running: `backend`, `frontend`, `db`.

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
-   **Database**: Ensure the `pgdata` folder is writable.
-   **Google OAuth**: Ensure your Google Console credentials have `https://secretsanta.yourdomain.com` listed in "Authorized JavaScript origins" and "Authorized redirect URIs".
