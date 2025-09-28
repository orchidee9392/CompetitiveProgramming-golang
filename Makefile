.PHONY: snippets paiza

# Generate VSCode snippets from Go helpers under lib.
snippets:
	go run ./tools/lib_2_snippet.go -lib lib -out .vscode/lib.code-snippets -scope go -v

PROBLEMS ?= A,B,C,D,E,F,G,H

# Scaffold AtCoder ABC contest directories.
abc%:
	go run ./tools/atcoder -contest abc$* -problems $(PROBLEMS)

paiza%:
	go run ./tools/paiza -problems $*