# Upload a new version to itch.io

1. Open Git Bash in the project folder and run: `./build_itch.sh 0.02`
2. On itch.io, click **Edit game** and upload `dist/mini-jetpack-itch-0.02.zip`.
3. Check **This file will be played in the browser**. Delete the old zip and save.
4. Play the game to test it. Then write a devlog.

`index.html` and `style.css` in this folder are the loading page.
Keep your screenshots in `screenshots/`. Upload them by hand. They are not in the zip.
The script sets the version number shown in the game menu from the `<version>` argument.
