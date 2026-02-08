exec 9>~/.moltbook.lock || exit; flock -n 9 || exit; ./moltbook-agent
