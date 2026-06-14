# Demo tape for douyin. Rendered with ascii-gif (github.com/tamnd/ascii-gif),
# which supplies the window chrome and theme; this file is just the action.
#
#   ascii-gif render docs/demo/douyin.tape -o docs/static/demo.gif
#
# douyin must be on PATH inside the recording shell.

Hide
Type "export PS1='$ ' PATH=/tmp:$PATH"
Enter
Type "clear"
Enter
Show

Sleep 500ms
Type "douyin hot --fields rank,word,hot_value -n 8"
Sleep 800ms
Enter
Sleep 3.5s

Type "douyin hot -n 5 -o jsonl | jq -r '.word'"
Sleep 800ms
Enter
Sleep 4s
