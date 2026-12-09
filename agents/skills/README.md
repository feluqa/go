# Agent skills

`skills/<name>/` holds agent skills for apps that use these packages, versioned with the module and
embedded in it. An app installs them, together with the skills of its panel packages, with:

```sh
laravel skills:install          # writes or updates .agents/skills/<name>/
laravel skills:install --check  # CI: fails when an installed skill is missing or out of date
```

Rerun it after `go get -u`. Installed folders carry a `.installed-by-skills-install` marker; the
command replaces only those, so the app's own skills stay as they are.

A panel package ships its skills by implementing `panel.SkillsPackage` (`Skills() fs.FS`, one folder
per skill with a SKILL.md), usually from an embedded `skills/` folder.
