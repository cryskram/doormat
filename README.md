# doormat

```sh
ssh -p 2222 hi.vageesh.in
```

Opens my portfolio in your terminal: projects with live status, a bit about me, and a guestbook. There is no shell behind it.
Bots knock all day looking for one. They get counted.

Signing the guestbook needs an SSH key, one entry per key. Without a key you can read everything.
To keep your keys to yourself: `ssh -p 2222 -o PubkeyAuthentication=no hi.vageesh.in`.

Built with Go and [Wish](https://github.com/charmbracelet/wish).

## Run it

```sh
go run .                 # listens on :2222, keeps its data in ./data
ssh -p 2222 localhost
```

On a server:

```sh
docker compose build --pull && docker compose up -d --wait
```

It listens on port 2222. To use 22, move your own sshd to another port first, then put `SSH_PORT=22` in `.env`.

Entries stay hidden until you approve them:

```sh
docker compose exec doormat /doormat pending
docker compose exec doormat /doormat approve 3f9a   # or reject, also for entries already shown
```

## What it stores

The `data` volume holds the server's host key, the guestbook and the bot count. An entry has a name, a message, a date
and a hash of the key. Passwords and commands that bots try are never recorded. The container log lists the addresses of visitors and bots
and is rotated. Keep the volume: with a new host key, every returning visitor gets a warning.
