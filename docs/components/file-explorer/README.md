# file-explorer

Native port of upstream `FileExplorer.tsx` + `file-explorer.css`: the project
tree, with the files the agent touched lettered M, A or D and the folders
that hold one dotted.

```go
th := tokens.Resolve(tokens.Studio, tokens.Dark)
view := fileexplorer.New(th, fileexplorer.Props{
    Tree:     fileexplorer.Tree(),
    Open:     []string{"src", "src/components"},
    Selected: "src/components/PlanCard.tsx",
})
```

`Demo` is live and `StageProps` is upstream's settled state: `src` and
`src/components` open, `PlanCard.tsx` selected, so the footer reads
`src/components/PlanCard.tsx`.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Tree` | `[]Node` | A node with `Children` is a folder. |
| `Open` | `[]string` | Paths of open folders, like `"src/components"`. |
| `Selected` | `string` | Path of the selected file. |
| `Query`, `OnlyChanged` | `string`, `bool` | The filter and the narrowed tree. |
| `Summary` | `func(changed int) string` | Footer while only changed files show; defaults to "6 files changed by the agent". |
| `FileIcon` | `func(name string) string` | Local icon names; the extension picks by default (`code`, `palette`, `image`, `file`). |
| `Placeholder` | `string` | `"Filter files"` by default. |
| `OnOpenChange`, `OnSelectedChange`, `OnQueryChange`, `OnOnlyChangedChange` | callbacks | Plain values. |
| `Live` | `*Live` | Optional signals for `Open`, `Selected`, `Query`, `OnlyChanged`; nil falls back to the static field. |

`Node`: `Name`, `Status` (`M`, `A`, `D`) and `Children`. Folders with a
changed file get a dot; the letters are `t.Warn`, `t.OK` and `t.Bad`.

## States

- Folder open/closed (chevron turns 90°, 14px step per level).
- Selected file: accent tint, path in the footer.
- Modified, added, deleted: letter, `Deleted` names struck through.
- Only changed: hides every untouched file, footer words the count.
- Filter: keeps names that contain the text and the folders leading to them,
  opening those folders; no match shows the empty state with Clear filter.
- The tree scrolls after ~11 rows (330px).

Rows are `treeitem`s with `aria-expanded` on folders and `aria-selected` on
files; the group is labelled "Files"; the filter is labelled "Filter files";
Only changed is a pressed toggle.

## Motion

Color changes use `--dm-t-fast`; the chevron rotates 90° with a Pose
transition; the footer path/summary morphs on change. Studio rows use 10px
corners and `--dm-row-on` for the selection; Blueprint uses `--dm-bp-pick` and
squares every corner.
