package main

type project struct {
	name    string
	summary string
	link    string
	monitor string // its name on the status page, if it is there
}

var work = []project{
	{"Nightjar", "A public status page for my websites, and the uptime monitor behind it. Go and Postgres, about 4 MB of memory per process when idle.", "https://nightjar.vageesh.in", "nightjar"},
	{"CommitFM", "Turns a year on GitHub into a vinyl record you can play, scratch and share.", "https://commitfm.vageesh.in", "commitfm"},
	{"Orbit", "My own small Heroku, still in progress: push from Git, get a container at <service>.vageesh.in.", "https://github.com/cryskram/orbit", ""},
	{"VeriDB", "Lets AI coding agents query a real PostgreSQL database, within limits set in one YAML file.", "https://github.com/cryskram/veridb", ""},
	{"Relith", "One local index of your code that every AI tool can query: search, symbols, references, dependency graph.", "https://github.com/cryskram/relith", ""},
	{"kiln-nix", "My workstation as code. Clone the repo, rebuild, and get the same machine back.", "https://github.com/cryskram/kiln-nix", ""},
	{"Circulet", "A campus marketplace for buying, selling and renting used things.", "https://circulet.vercel.app", "circulet"},
	{"doormat", "This. One Go binary that answers SSH with a portfolio instead of a shell.", "", ""},
}

const aboutText = `I'm Vageesh. I build backend systems and the infrastructure under them.

I like technology most while it's changing, which works out, because it never stops. I want to know how each new thing actually works, and I usually find out by building something small with it.

Lately that means Go services, deploy tooling, and servers I'd rather describe in a file than click together. My laptop works the same way: clone one repo, rebuild, and NixOS gives me the same machine back, theme and all.

I'm studying at BMSCE in Bengaluru, where coursework and side projects fight over my evenings. The side projects usually win.

now      SRE intern at TapInvest, before that backend
before   Research intern at Samsung R&D Institute Bangalore

web      https://www.vageesh.in
github   https://github.com/cryskram
linkedin https://linkedin.com/in/vageeshgn`
