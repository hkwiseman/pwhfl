# Setting up the production server

A one-time guide for a fresh Hetzner Cloud server. After this, each release
is one command: `deploy/deploy.sh` (see [Deploying](#7-deploying)).

Everything here runs the stack from `compose.prod.yaml`: Caddy on ports 80
and 443, with the API and Postgres on a private Docker network.

## 1. Create the server (Hetzner Cloud Console)

1. **Add your SSH key** under _Security → SSH keys_ (the public key, e.g.
   `~/.ssh/id_ed25519.pub`). The server is created with password login off.
2. **Create a Firewall** under _Firewalls_ with these inbound rules, and
   nothing else:

   | Protocol | Port | Source                           | Why                    |
   | -------- | ---- | -------------------------------- | ---------------------- |
   | TCP      | 22   | your home IP, if it's stable; otherwise any | SSH        |
   | TCP      | 80   | any IPv4 and IPv6                | Let's Encrypt, redirect |
   | TCP      | 443  | any IPv4 and IPv6                | HTTPS                  |
   | UDP      | 443  | any IPv4 and IPv6                | HTTP/3                 |

   Use Hetzner's firewall rather than `ufw` on the server: Docker writes its
   own iptables rules that skip `ufw`, but it can't skip a firewall that
   sits outside the machine.
3. **Create the server**: image _Ubuntu 24.04_, your SSH key, the firewall,
   IPv4 + IPv6. Size and location: see the notes in the deploy PR (a 4 GB
   plan is plenty to start).

## 2. First login: updates, a deploy user, SSH lockdown

```sh
ssh root@SERVER_IP

apt update && apt full-upgrade -y
apt install -y unattended-upgrades git curl
dpkg-reconfigure -plow unattended-upgrades     # answer Yes: security updates install themselves

# A normal user to run the site. Copy root's authorized SSH key to it.
adduser --disabled-password --gecos "" deploy
install -d -m 700 -o deploy -g deploy /home/deploy/.ssh
install -m 600 -o deploy -g deploy /root/.ssh/authorized_keys /home/deploy/.ssh/
usermod -aG sudo deploy
passwd deploy                                    # for sudo only; SSH stays key-only
```

Turn off root and password logins. Test logging in as `deploy` in a second
terminal **before** closing this one:

```sh
cat >/etc/ssh/sshd_config.d/10-pwhfl.conf <<'CONF'
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
CONF
sshd -t && systemctl reload ssh
```

## 3. Install Docker

From Docker's own apt repository (the Ubuntu `docker.io` package lags
behind). These are the steps from
<https://docs.docker.com/engine/install/ubuntu/>; check that page for changes.

```sh
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
sudo tee /etc/apt/sources.list.d/docker.sources <<SRC
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}")
Components: stable
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/docker.asc
SRC
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
docker version    # Engine must be 28.3.3 or newer (see README)
```

Let the deploy user run Docker without sudo. Note that membership in the
`docker` group is as powerful as root, which is why only `deploy` gets it.

```sh
sudo usermod -aG docker deploy
exit    # log in again so the new group applies
```

## 4. Point the domain at the server

At your DNS provider, add an **A** record for the domain with the server's
IPv4 address and an **AAAA** record with its IPv6 address. Wait until
`dig +short YOUR_DOMAIN` shows the server's address before step 6: Caddy
asks Let's Encrypt for a certificate on first start, and Let's Encrypt
checks the domain points here.

## 5. Get the code and settings

```sh
sudo install -d -o deploy -g deploy /srv/pwhfl
git clone https://github.com/hkwiseman/pwhfl.git /srv/pwhfl
cd /srv/pwhfl

cp .env.prod.example .env
chmod 600 .env
openssl rand -hex 32      # paste this as POSTGRES_PASSWORD
nano .env                 # fill in SITE_ADDRESS, ACME_EMAIL, POSTGRES_PASSWORD, PWHL_FEED_KEY
```

Keep a copy of `.env` in your password manager. Without `POSTGRES_PASSWORD`
the backups still restore, but the running stack can't connect.

## 6. Backups

```sh
sudo install -d -m 700 -o deploy -g deploy /var/backups/pwhfl
sudo cp deploy/systemd/pwhfl-backup.* /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now pwhfl-backup.timer
systemctl list-timers pwhfl-backup.timer     # shows the next run
```

The first backup runs tonight; `deploy.sh` also backs up before every
deploy. See "Backups" in the README for restoring.

## 7. Deploying

The first deploy and every later one:

```sh
cd /srv/pwhfl
deploy/deploy.sh             # latest main
deploy/deploy.sh 1a2b3c4     # or a specific commit that's on main
```

It backs up, builds, restarts, and waits for `https://YOUR_DOMAIN/api/health`
to answer. If the new version isn't healthy within 3 minutes, it goes back
to the commit that was running and exits with an error. `.deploy-history`
lists what was deployed when.

Then load the data (the same commands as on your laptop, run inside the
API image):

```sh
docker compose -f compose.prod.yaml run --rm api import-rosters -season 8
docker compose -f compose.prod.yaml run --rm api import-games -season 8
docker compose -f compose.prod.yaml run --rm api verify-games -season 8
```

## Day to day

| Task                         | Command (in `/srv/pwhfl`)                                  |
| ---------------------------- | ---------------------------------------------------------- |
| See what's running           | `docker compose -f compose.prod.yaml ps`                   |
| Follow the API's logs        | `docker compose -f compose.prod.yaml logs -f api`          |
| Open a database shell        | `docker compose -f compose.prod.yaml exec db psql -U pwhfl` |
| List backups                 | `ls -lh /var/backups/pwhfl`                                |
| Disk space                   | `df -h /` and `docker system df`                           |
