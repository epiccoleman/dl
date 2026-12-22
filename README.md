# dl

Here's a problem I ~have~ had often. 

I download some thing, and I want it in my working directory. 

But I don't know what it's called. And now I have to `ls ~/Downloads` and sort it and grep it and otherwise dissatisfy my ADHD-sloprotted brain. 

So: 

```sh
dl yoink
```

Is the download in the room with us today? (yes, it is, that's the point, keep up)

## Installation

This is for MacOS. I don't need it for Linux so I didn't bother. If you want a Linux one, fork it and ask your agent, and send me a PR. 

On macOS with Go and the Xcode command line tools installed: 

* run `./build.sh`
* put the resulting `dl` binary somewhere on your PATH. where? you decide, i'm not your dad

You'll also want `fzf` installed so the picker works good. but you're cool enough to download my code, so you definitely already have that. _RIGHT?_

If you don't have it things still work, just not as goodly. but hey, if you wanna live like a caveman that's your business.

## Usage

```sh
dl peek       # newest five files in ~/Downloads
dl peek 10    # let's see a few more
dl yoink 3    # move the third one here
dl copy       # copy the newest here
dl open 2     # open the second one in its default app
dl path       # print the newest file's absolute path
```

If all you remember is that the name had a Q in it somewhere, run `dl` and start typing, fzf will help you narrow it down. the sort will remain newest first. 

Once you've found the file, you have some options:

* `Enter` moves the file to your $PWD 
* `Ctrl-Y` copies the file. I don't know why you'd want this honestly, but this is vibecoded, so... 
* `Ctrl-O` opens the file. This uses the MacOS `open` command. You could probably use `xdg-open` or something if you're using Linux, idk. 
* `Ctrl-P` prints the path 
* `Esc` bails out.

Use `-i` instead of a number with yoink, copy, open or path to pick a file and have Enter do that particular thing. 

```sh
archive="$(dl path -i)" && unzip "$archive"
```

Each run checks the top level of `~/Downloads` again. Dotfiles, symlinks, directories and common partial downloads are skipped. Files sort by modification
time, then filename for ties. A download that kept its old timestamp might be further down the list than Finder's Date Added would suggest. 

Moves and copies fail if the name is taken. Cancellation and errors exit nonzero. Only `peek` and `path` normally write to stdout.

Released under the WTFPL. 

Copyright © 2026 Eric Coleman eric@epiccoleman.com

This work is free. You can redistribute it and/or modify it under the
terms of the Do What The Fuck You Want To Public License, Version 2,
as published by Sam Hocevar. See the LICENSE file for more details.
