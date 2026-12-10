# Recording testdata/layoutfuzz.json

`TestLayoutFuzz` (`guigo/ui/layout_fuzz_test.go`) compares 1.0's layout with the
boxes Guigo laid out before 1.0, at commit 53e31139c. To record them again:

```sh
git worktree add --detach /tmp/prev 53e31139c
cp guigo/ui/render/text/fixed.go /tmp/prev/internal/text/
cp guigo/ui/layout_fuzz_spec_test.go guigo/ui/testdata/layoutfuzz-record/record_test.go /tmp/prev/ui/
git -C /tmp/prev apply "$PWD/guigo/ui/testdata/layoutfuzz-record/tester_text.patch"
cd /tmp/prev/ui
FZ_OUT=/tmp/cases.json FZ_FROM=0 FZ_SEEDS=600 go test -run 'TestRecordLayoutFuzz$'
```

`FZ_IN` records the boxes of the cases in a file instead, as the trees
in `layoutfuzz.json` that carry a `Root`. A case without one is
`fzMake`'s tree of its seed, and keeps only its boxes.
