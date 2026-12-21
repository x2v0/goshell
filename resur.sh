{
  cat ~/deepsick/AGENTS.md
  cat ~/deepsick/TEST.md
  cat ./*.md
#  history | tail -300
  git log --oneline --all --decorate -30
} | termux-clipboard-set
