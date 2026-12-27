# dft

Don't Forget This: a small to-do list for each day, in your terminal. It only
prints, it never takes over the screen.

```console
$ dft buy bread, call mom
Tue 22 Dec 2026  #3
  1 ○ buy bread
  2 ○ call mom
```

## Install

```sh
go install bnema.dev/dft@latest
```

Linux and macOS, Go 1.27 or newer.

## Usage

| Command | Effect |
| --- | --- |
| `dft buy bread` | Add a task to today's list |
| `dft buy milk, call mom` | Add two tasks |
| `dft` | Show what is left to do, or nothing when all is done |
| `dft -d 1` | Check task 1 of the latest list; run it again to uncheck it |
| `dft -d 1,3` | Check tasks 1 and 3 of the latest list |
| `dft -d 1 3` | Check task 1 of list 3 |
| `dft -d 1,2 3` | Check tasks 1 and 2 of list 3 |
| `dft -l` | Show today's list and the previous ones with their IDs |
| `dft -l 2` | Show list 2 |
| `dft -l --json` | Print the lists as JSON |

Write the list ID without `#`: your shell reads `#3` as a comment, and `dft`
would check the latest list instead. The latest list is the one with the highest ID. Unfinished tasks stay in the list
of their day. `dft` keeps showing them with their numbers, from the last 10 lists
by default (see `history` below):

```console
$ dft
Wed 23 Dec 2026  #4
  1 ○ water the plants
Tue 22 Dec 2026  #3
  2 ○ call mom
```

`--json` works with every command and always prints an array of lists, `[]` when
there is nothing to show. When adding a task, put it first: `dft --json buy bread`.

```console
$ dft -l 3 --json
[
  {
    "id": 3,
    "date": "2026-12-22",
    "tasks": [
      {
        "number": 1,
        "text": "buy bread",
        "done": true
      },
      {
        "number": 2,
        "text": "call mom",
        "done": false
      }
    ]
  }
]
```

IDs follow the order of dates: they shift if you add or delete an older file. In
scripts, rely on `date`.

A comma always starts a new task. Quote sentences that contain `'`, `&` or other
characters special to your shell.

## Show the list when a shell opens

fish, in `~/.config/fish/functions/fish_greeting.fish`:

```fish
function fish_greeting
    type -q dft; and dft
end
```

bash or zsh, at the end of `~/.bashrc` or `~/.zshrc`:

```sh
[[ $- == *i* ]] && command -v dft >/dev/null && dft
```

## Files

Each day is a Markdown file you can edit by hand, such as
`~/.local/share/dft/2026-12-22.md`:

```markdown
- [x] buy bread
- [ ] call mom
```

The optional config file is `~/.config/dft/config`, or
`~/Library/Application Support/dft/config` on macOS:

```ini
dir     = ~/notes/dft   # where the lists are (default: ~/.local/share/dft)
history = 10            # how many previous lists `dft` and `dft -l` look at
```

`dir` must be absolute or start with `~/`. `XDG_DATA_HOME`, `XDG_CONFIG_HOME` and `NO_COLOR` are respected.

## License

[AGPL-3.0](LICENSE)
