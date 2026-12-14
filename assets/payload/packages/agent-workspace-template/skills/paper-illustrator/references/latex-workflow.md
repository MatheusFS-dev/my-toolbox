# LaTeX and TikZ workflow

## Design at publication width

Find the intended final width from the user's instructions or the manuscript. If no single-column width is supplied, use 85 mm as a starting assumption and say so. For a two-column figure, inspect the manuscript or ask for the width. The actual publication layout controls readability.

Lay out at the intended size with short line-wrapped labels, parameterized spacing, consistent node styles, and anchored arrows. Route feedback paths around objects with sufficient clearance. Draw technical glyphs with TikZ primitives in scoped coordinates. Use the reference paper's four colors only as optional defaults. Colors, line styles, shapes, and arrows that carry scientific meaning need direct labels or a key. Distinguish comparable repeated elements consistently.

## Clearance and centering

Every container needs visible inner margin. Keep at least 1.5 mm at final printed size between any text, glyph, or child box and the border of its container, including nodes, panels, legends, keys, and drawn glyphs such as chips or icons with text inside. Keep the same minimum between neighboring boxes. When children are placed at absolute coordinates, derive their positions from the container bounds with a named margin instead of hard-coding them. Compute the extent of each child as its center plus half its width, inner sep included, and include labels anchored above or below it. Prefer enlarging the container, or shortening a label, over shrinking text.

Center labels vertically. A single-line label in a framed box, legend, or key needs equal space above its cap height and below its baseline. Default node and legend sizing reserves the full font descent below the text, so the bottom gap looks larger than the top gap. For rows of comparable nodes, set `text height` and `text depth` explicitly, for example `text height=1.6ex,text depth=0.25ex`, or align on `base`. Centre multi-line text horizontally inside its container with `align=center`. Apply the same check to legends produced by plotting libraries in the same figure set. For example, Matplotlib legends need their frame's bottom edge raised by about 0.28 times the font size.

Do not shrink a dense figure to fit and accept unreadable text. Reallocate space, simplify only nonessential visual details, split panels, or discuss a larger figure with the user. If scaling is necessary, inspect the final effective type size and stroke widths after scaling. Preserve supplied labels, symbols, and relationships.

## Preflight and compile

Check `pdflatex --version`, `kpsewhich standalone.cls`, and `kpsewhich tikz.sty`. Check the package files used by the figure as well. For the optional command-line preview and metadata checks, check `pdfinfo`, `pdffonts`, and `pdftoppm`. A missing compiler or required package prevents PDF delivery. Do not install it or use another drawing method silently. A missing renderer prevents visual approval unless another actual PDF viewing capability is available.

Compile from the directory containing both files:

```bash
pdflatex -no-shell-escape -interaction=nonstopmode -halt-on-error figure.tex
```

Ensure the output is fresh and the command succeeds. Inspect the log for undefined control sequences, missing colors or fonts, and overfull boxes. Resolve unexpected overfull horizontal and vertical boxes, then recompile and inspect the result. Remove or isolate an old output before compiling so a failed run cannot be mistaken for a new result. Resolve manuscript-only acronyms, colors, and custom macros explicitly in the source bundle, preserving their meaning. If the source does not establish a macro's meaning, ask rather than guessing. Keep auxiliary build files out of final deliverables.

```bash
pdfinfo figure.pdf
pdffonts figure.pdf
pdftoppm -singlefile -png -r 300 figure.pdf figure
```

Confirm one page and tight page dimensions. Inspect the font list and use PDF inspection or actual rendering to confirm the artwork is vector and complete. `pdffonts` alone cannot prove all content is vector. View the resulting page at the actual publication width and inspect it at a larger scale for clipping and collisions. If a PNG preview is delivered, derive it from that same final PDF, then verify it displays the whole page.

## Manuscript inclusion

The bundled wrapper loads `amsmath`, `amssymb`, `xcolor`, `tikz`, and `arrows.meta,positioning,calc,fit,backgrounds`. A manuscript must load the packages and libraries actually used by its adapted drawing. Include the body with `\input{figure.tikz}` inside the manuscript's own `figure` environment, and put its caption and label in the manuscript. Do not use `standalone`'s document class inside the manuscript. Ensure required file paths resolve in the manuscript's build context. An exported standalone PDF can alternatively be included with `\includegraphics`.

The drawing body defines its colors and styles locally so unrelated manuscript figures are not affected. When adapting an existing figure, preserve its source organization and avoid renaming or moving unrelated content.
