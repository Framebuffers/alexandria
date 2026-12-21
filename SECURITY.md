# Security policy

## Report a vulnerability

Do not open a public issue for a security problem.

Use GitHub's private reporting instead: open the **Security** tab of this repository and choose **Report a vulnerability**. Say what you found, how to reproduce it, and which commit you tested. The maintainer reads reports and replies as time allows. This is a personal project, so there is no fixed response time.

## Supported versions

There are no releases yet. Only the latest commit on the default branch gets fixes.

## What is in scope

- The vault and the keyring: how BCN keys and the data key are stored and unlocked.
- API tokens and their scopes.
- Login, sessions, cookies and the login limits.
- The proxy settings (`TRUSTED_PROXIES`, `APP_BIND`, `SESSION_SECURE_COOKIE`).
- The Docker setup: `./setup` and the compose files.

## What is not in scope

- Problems in the BCN's own service or data.
- Problems that need control of the server, the database or `.env` first.
- Deployments that ignore the warnings in the README, such as `TRUSTED_PROXIES=*` on a port that other people can reach.
- Problems in third-party packages. Report those to the package. A fix here follows when the package is fixed.

## Running it safely

- Keep `.env` private. It holds the app key and the database password.
- Create the first account before you expose the app. The first visitor to `/setup` becomes the owner.
- If people outside a private network can reach the app, serve it over HTTPS. See "Detrás de un proxy inverso" in the README (in Spanish).
- If you think a BCN key was exposed, replace it with the BCN and store the new one on the Keys page.
