# STC2STW (Sillytavern Card -> Sillytavern World)

a simple conversion program shamefully vibecoded in golang by OpenAI Codex to turn sillytavern characters into a sillytavern lorebook. oh yeah and it also works for personas probably.

# try it on web

you can also try a wasm powered version of this on the web. the source for it lives in `web/` (with the wasm glue in `cmd/stc2stw-wasm`), and the wasm is built at deploy time by `scripts/build-web.sh`
here: [stc2stw-web-experimental](https://stc2stw-web-experimental.vercel.app/)

nothing leaves your device as this is the same thing as the cli version just with a web interface that loads a wasm release of stc2stw at startup. it has the same options: insertion position, `--no-compact`, `--add-creator-notes`, `--mass`, persona selection, and `--upgrade` (pick an existing lorebook json to merge into). the download button replaces `--out`, and `--verbose` is cli only.

# building

get go. possibly the latest go. i use go from nix, so if you have nix, then `nix-shell -p go`

then clone this repo, and compile it by going:
```bash
go build -o stc2stw cmd/stc2stw/main.go
```

congratz.

to build and serve the web version as a container:
```bash
docker build -t stc2stw-web .
docker run --rm -p 8080:80 stc2stw-web
```
it builds the wasm inside the image and nginx serves `web/` on port 80. then open http://localhost:8080.

# usage

stc2stw by default works by you providing a character card. the most basic usage of stc2stw is:
```bash
./stc2stw <Character Card>.png
```

and the result will be printed in your terminal. You'd typically wanna redirect this to a file somehow... for that you can use `--out` or `-o` like:
```bash
./stc2stw <Character Card>.png -o Some_Creative_Name.json
```

wow. you can now import that right into sillytavern!

note: `Creator Notes` are omitted by default from generated entries. if you want them included, pass `--add-creator-notes` or `-C`.

you can also put personas from persona backups into a lorebook! on sillytavern you go to Personas > Backup and you get a json...

and if you feed it to stc2stw like thiiis:
```bash
./stc2stw persona_<date>.json --persona (or -p) "user" (case insensitive)
```

stc2stw will make a lorebook with said persona in it.

okay but that's cool. but you're not gonna be expected to manually create a lorebook for e a c h of your characters right?

surprise we have mass mode `--mass`

so you can literally go:
```bash
./stc2stw Character1.png Character2.json (oh yeah btw character json exports are supported too) --mass -o party.json
```

persona syntax changes in mass mode as `--persona` is disabled. instead you will need to define personas like `<Source export file>.json:<Persona name>`

as a better example:
```bash
./stc2stw Character1.png Character2.json persona_<date>.json:Mario (also case insensitive) --mass
```

# updating an existing lorebook

by default stc2stw makes a brand new lorebook every run. if you already have a lorebook with multiple characters in it and just want to refresh one of them, use `--upgrade` or `-u` pointing at the existing json:
```bash
./stc2stw <Character Card>.png -u my_lorebook.json -o my_lorebook.json
```

stc2stw will match the newly generated entries against the existing ones by entry name (the entry comment, case insensitive):
- if an entry with the same name exists, it gets rewritten with the new one (uid and display order are kept)
- if it does not exist yet, it gets added at the end
- everything else in the lorebook stays untouched

so if Wren changed, rerunning with the new Wren card rewrites the Wren entry and leaves the rest of the book alone.

# compacting embedded lorebooks

by default stc2stw will also compact embedded lorebooks found inside character cards or personas into the generated output lorebook.

that means:
- the normal main entry for the character/persona is still generated
- embedded WI entries are copied over too
- copied entries are renamed like `(src: Alice) -> Capital City`
- the source character/persona name is added as a secondary trigger so the copied lore is scoped to that source

if you want the old behavior and only want the generated main entry, use:
```bash
./stc2stw Character.png --no-compact
```

# configuring insertion position

by default stc2stw will make all entries be inserted as "@D 👤", aka as a user role message. usually this is fine! but sometimes on some models and presets, this might actually be **evil**, and may cause the AI to have no idea what the fuck is going on.

luckily there's a `--position` or `-P`!

by default it's set to "@duser" or "@D 👤", god i hate typing emojis in vim. but here is precisely all the options you have:

- `bchar`: Before Char Defs
- `achar`: After Char Defs
- `bex`: Before Example Messages
- `aex`: After Example Messages
- `tan`: Top of AN
- `ban`: Bottom of AN
- `@dsys`: @D ⚙️
- `@duser`: @D 👤
- `@dass`: @D 🤖
- `outlet`: Outlet (use with {{outlet::stc2stw}} :3)

note: the meaning of these can be found on the sillytavern docs, here: [Insertion Position](https://docs.sillytavern.app/usage/core-concepts/worldinfo/#insertion-position)

now if you ask me on how the fuck do these work. i'll have no clue. lorebooks are still arcane magic for me.
