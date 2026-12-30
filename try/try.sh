#!/usr/bin/env bash
# Drives the real cmdk in tmux and checks what the screen shows (KEV-2183). Throwaway.
set -u
PART=$2
TMUX_BIN=$(type -P tmux)
tmux() { "$TMUX_BIN" -L "kev-$PART" "$@" 2>/dev/null </dev/null; }
trap 'tmux kill-server' EXIT
W=$(cd "$(mktemp -d)" && pwd -P); REALHOME=$HOME; fails=0; n=0
ok()   { echo "PASS $*"; }
bad()  { echo "FAIL $*"; fails=$((fails+1)); echo "----- screen"; scr; echo "-----"; }
scr()  { tmux capture-pane -p -t "$S"; }
wait_for() { local i; for i in $(seq 1 "${T:-60}"); do scr | grep -qF -- "$1" && return 0; sleep .25; done; return 1; }
has()  { if wait_for "$1"; then ok "$C: shows '$1'"; else bad "$C: should show '$1'"; fi; }
hasnt(){ sleep 1; if scr | grep -qF -- "$1"; then bad "$C: should not show '$1'"; else ok "$C: no '$1'"; fi; }
key()  { tmux send-keys -t "$S" "$@"; sleep .4; }
typ()  { tmux send-keys -t "$S" -l -- "$1"; sleep 1.2; }
q()    { key C-u; typ "$1"; }
start(){ # shell dir
  n=$((n+1)); S=t$n; local rc="$W/rc/$1"
  case $1 in
    zsh)  tmux new-session -d -s $S -x 180 -y 45 -c "$2" "env HOME=$H ZDOTDIR=$W/rc/zsh zsh -i" ;;
    bash) tmux new-session -d -s $S -x 180 -y 45 -c "$2" "env HOME=$H /bin/bash --rcfile $W/rc/bashrc -i" ;;
    fish) tmux new-session -d -s $S -x 180 -y 45 -c "$2" "env HOME=$H SHELL=$(type -P fish) fish --no-config -i -C 'command cmdk init | source; function fish_prompt; echo \"READY> \"; end'" ;;
  esac
  wait_for "READY>" || bad "$C: shell did not start"; }
run()  { tmux send-keys -t "$S" "$1" Enter; wait_for "^T [ ] ignored  ^G [ ] changed" && ok "$C: opens with both toggles off" || bad "$C: header missing after '$1'"; sleep "${2:-1}"; }
stop() { tmux kill-session -t "$S" 2>/dev/null; }

mkdir -p "$W/bin" "$W/rc/zsh" "$W/home/homedir" "$W/outside/folder"
cp "$1" "$W/bin/cmdk"; export PATH="$W/bin:$PATH" EDITOR=fake-editor
cat > "$W/bin/fake-editor" <<'X'
#!/bin/sh
for p in "$@"; do echo "OPENED [$p] says $(cat "$p")"; done
X
chmod +x "$W/bin/fake-editor"
printf 'eval "$(command cmdk init)"\nPROMPT="READY> "\n' > "$W/rc/zsh/.zshrc"
printf 'eval "$(command cmdk init)"\nPS1="READY> "\n' > "$W/rc/bashrc"
H=$W/home; R=$W/repo; mkdir -p "$R/sub" "$R/node_modules/pkg"; cd "$R"
git init -q; git config user.email t@example.invalid; git config user.name t
echo aaa > tracked.txt; echo bbb > modified.txt; echo ccc > deleted.txt; echo ddd > sub/inner.txt; echo eee > sub/quiet.txt
printf 'secret.log\nnode_modules/\n' > .gitignore; git add -A; git commit -qm x
echo m2 >> modified.txt; echo s > staged.txt; git add staged.txt; echo u > untracked.txt; rm deleted.txt; echo i2 >> sub/inner.txt
echo LOG > secret.log; echo pkg > node_modules/pkg/index.txt
echo out > "$W/outside/plain.txt"; echo spaced > "$W/outside/ lead.txt"; echo dashed > "$W/outside/-dash.txt"; printf 7 > "$W/outside/onebyte"
cp /bin/ls "$W/outside/universal"

echo "== environment"; sw_vers 2>/dev/null; uname -m; fzf --version; fd --version; zsh --version; /bin/bash --version | head -1; fish --version
echo "== file -b --mime /bin/ls"; file -b --mime /bin/ls | od -c; echo "== with -L"; file -b -L --mime /bin/ls

case $PART in zsh|bash|fish)
for sh in $PART; do
  C="$sh repo root"; start $sh "$R"; run cmdk
  q secret.log; hasnt "LOG"; key C-t; has "^T [x] ignored"; has "secret.log"; key C-t; has "^T [ ] ignored"
  key C-u; key C-g; has "^G [x] changed"
  for f in modified.txt staged.txt untracked.txt sub/inner.txt; do has "$f"; done
  for f in tracked.txt.x deleted.txt quiet.txt secret.log; do hasnt "$f"; done
  scr | grep -v untracked | grep -q ' tracked.txt' && bad "$C: tracked.txt listed" || ok "$C: unchanged file left out"
  q modified.txt; key Enter; has "/modified.txt] says bbb"; stop
  C="$sh subfolder"; start $sh "$R/sub"; run cmdk
  key C-g; has "^G [x] changed"; has "../modified.txt"; has "inner.txt"
  key C-t; has "^T [x] ignored  ^G [x] changed"; q ../modified; key Enter; has "/modified.txt] says bbb"; stop
  C="$sh outside a repo"; start $sh "$W/outside"; run cmdk
  key C-g; has "not a git repository"; has "plain.txt"; key C-t; has "^T [x] ignored"; key C-g; has "^G [ ] changed"
  q plain.txt; key Enter; has "/plain.txt] says out"; stop
done

;;
flags)
for flag in -o -s; do
  C="zsh cmdk $flag"; start zsh "$R"; run "cmdk $flag"; key C-t; has "secret.log"; key C-g; has "^G [x] changed"; has "modified.txt"
  [ $flag = -o ] && hasnt "inner.txt" || has "sub/inner.txt"; key Escape; has "READY>"; stop
done

;;
picks)
pick() { C="zsh pick: $1"; start zsh "$W/outside"; run cmdk; }
pick "text file and directory"; q plain.txt; key Tab; q folder; key Tab; key Enter; has "/plain.txt] says out"
key pwd Enter; has "$W/outside/folder"; stop
pick "leading space"; q lead.txt; key Enter; has "/ lead.txt] says spaced"; stop
pick "leading dash";  q dash.txt; key Enter; has "/-dash.txt] says dashed"; stop
pick "one byte";      q onebyte; key Enter; has "/onebyte] says 7"; stop
pick "universal binary"; q universal; has "universal"; key Enter; has "READY>"; hasnt "OPENED"; stop

;;
misc)
C="two windows"; start zsh "$R"; A=$S; run cmdk; start zsh "$R"; B=$S; run cmdk; key C-t; has "^T [x] ignored"; S=$A; hasnt "[x]"; stop; S=$B; stop
C="real vim"; start zsh "$R"; key "unset EDITOR" Enter; run cmdk; key C-g; has "^G [x] changed"; q staged; key Enter; has 'staged.txt" 1L'; stop
C="double press"; start zsh "$R"; run cmdk; tmux send-keys -t "$S" C-t C-t C-t; has "^T [x] ignored"; stop
;;
realhome)
H=$REALHOME; C="real home"; start zsh "$R"; T=240 run cmdk 5; key C-g; has "^G [x] changed"; has "sub/inner.txt"; key C-g; key C-t; T=240 has "^T [x] ignored"; q secret.log; T=240 has "LOG"; stop
esac
echo "== leftovers in $TMPDIR"; sleep 1; ls "${TMPDIR:-/tmp}" | grep cmdk || echo none
echo "== $fails failed"; [ $fails = 0 ]
