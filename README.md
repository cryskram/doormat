# doormat

```sh
ssh hi.vageesh.in
```

Opens my portfolio in your terminal: projects with live status, a bit about me, and a guestbook. There is no shell behind it.
Most of what knocks on port 22 is a bot looking for one. They get counted.

Signing the guestbook needs an SSH key, one entry per key. Without a key you can read everything.
To keep your keys to yourself: `ssh -o PubkeyAuthentication=no hi.vageesh.in`.

Built with Go and [Wish](https://github.com/charmbracelet/wish).

## Run it

```sh
go run .                 # listens on :2222, keeps its data in ./data
ssh -p 2222 localhost
```

On a server:

```sh
echo SSH_PORT=22 > .env  # move your own sshd to another port first
docker compose build --pull && docker compose up -d --wait
```

Entries stay hidden until you approve them:

```sh
docker compose exec doormat /doormat pending
docker compose exec doormat /doormat approve 3f9a   # or reject, also for entries already shown
```

## What it stores

The `data` volume holds the server's host key, the guestbook and today's bot count. An entry has a name, a message, a date
and a hash of the key. Passwords and commands that bots try are never recorded. The container log lists visitors' addresses
and is rotated. Keep the volume: with a new host key, every returning visitor gets a warning.
