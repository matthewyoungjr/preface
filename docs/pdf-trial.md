# PDF trial

Question: can we turn the owner's PDFs into the internal book well enough to read them in the Book layout?

## Answer

**Yes for prose and code. No for books full of formulas.** Of the owner's four books, three read well in the Book layout. The algorithms textbook must open As printed.

- Use **PDFium** through `go-pdfium` in WebAssembly mode. It gave us everything we needed: text, exact positions, fonts, contents, drawings and page images.
- Build **As printed** first. It works for every file that opens, and drawing a page takes under 10 ms, or about 100 ms for a scan.
- Then build the **Book layout**. Open a PDF in it by default only when the rule below says so.

The trial code was in `cmd/pdftrial`. The importer in `internal/importer/pdf` replaced it, and the folder is gone. The commit before "chore: remove the PDF trial command" still has it.

## Files

Four are the owner's books. Seven are free PDFs, chosen for other kinds and for exact scores.

| File | Whose | Kind | Pages | Book layout |
|---|---|---|---|---|
| A Go programming book | Owner | Programming, much code | 284 | Good |
| A software design book | Owner | Prose, many diagrams | 422 | Good |
| A book on performance | Owner | Programming, charts | 266 | Good |
| An algorithms textbook | Owner | Formulas and pseudocode | 1,313 | Wrong symbols in the text |
| Pro Git | Free | Programming, screenshots | 501 | Good |
| Think Python | Free | Programming, some diagrams | 244 | Good |
| The Time Machine | Free | Novel | 120 | Good |
| Algorithms (Erickson) | Free | Formulas and pseudocode | 472 | Readable, with faults |
| SICP | Free | Programming, faulty fonts | 883 | Letters missing |
| ResNet paper | Free | Two columns, formulas | 12 | Readable, with faults |
| The Elements of Euclid | Free | Scan with hidden text | 536 | Not usable |

## Results

*Pro Git* also exists as an EPUB of the same release, so it gives exact scores. The other results come from parsers, counts and reading sample pages next to the print.

| Check | Result |
|---|---|
| Reading order | *Pro Git*: 134,974 phrases compared, none out of order. Two columns also read correctly |
| Text complete | *Pro Git*: 97.6% of all 8-word runs match. Most of the rest are the contents page, tables and callout numbers |
| Headers and page numbers | Removed in all text PDFs. None seen in the pages read |
| Split words | Rejoined with the book's own vocabulary. A word that the book writes only once can lose a real hyphen: "stored-program" became "storedprogram" |
| Code, characters | *Pro Git*: 878 of 886 listings have every character |
| Code, exact lines | *Pro Git*: 94.4%. The rest are lines wrapped in print, tabs shown as spaces, box-drawing characters and some shifted listings |
| Code, indentation | The Go programming book: 311 of 312 listings parse as Go. The other one is in the book's own language. *Think Python*: 170 of 192 parse, and the other 22 are methods shown alone, deliberate errors or code mixed with output |
| Listings over two or more pages | Joined into one |
| Headings | *Pro Git*: 527 of 566, with 6 extra |
| Contents | Taken from the PDF outline. Entries found on their page: 77 of 77, 51 of 51, 214 of 220 and 258 of 287 in the owner's books. The free PDFs range from all of them to 122 of 140 in *SICP* |
| Figures | Kept as images near their text, drawings included. In 24 samples from *Algorithms*, 22 were right. All 24 from the software design book were right. In the algorithms textbook, labels at the edge of a figure are often cut off |

### Formulas

- **Inline, simple:** good. Letters, subscripts and powers become text: *T(n) = 2T(n − 1) + 1*, 2⁶⁴.
- **Inline, tall:** bad. A small matrix or a fraction inside a sentence becomes loose digits.
- **On their own line:** kept as images, with the text stored for search. In 40 samples from *Algorithms*, 28 were right. The other 12 were cut off, or were the end of a sentence. In the algorithms textbook only about half were right.

### Pseudocode

- Found by its line numbers, or by its words and symbols, because it is not in a fixed-width font. In 24 samples from *Algorithms*, 20 were right, with line breaks and indentation.
- The algorithms textbook numbers its lines, which makes them easy to find. In 24 samples, 22 were right and 2 were not algorithms. Almost all stay images, because the symbols are wrong.
- **Two algorithms side by side get mixed together.** In *Algorithms*, all of the bad samples but one had this fault. P1 must use the printed frames to separate them.
- Some algorithms stay images because they were taken for a figure or a formula. They are readable, but not as text.

### Wrong symbols

Some PDFs do not say which character a symbol is. The text is then wrong without any sign of it: `v ≠ s` reads as `v 6= s`, `⌊n/2⌋` as `bn/2c`, and `u→v` loses its arrow.

There are two cases:

- **The font has no character map.** PDFium marks these characters.
- **The font has a wrong map.** PDFium does not mark them. The algorithms textbook does this: `A[1..n]` reads as `AŒ1 : : n` and `=` as `D`. The trial finds these fonts because they also return control characters, which a sound font never does. This did not change the counts of the seven free PDFs. A wrong font that returns no control characters would still be missed.

What the trial does with them:

- TeX symbol fonts have fixed codes. The trial corrected 1,255 symbols in *Algorithms* this way.
- 751 stayed unknown there. In the algorithms textbook the count is 167,000, which includes correct letters from the same fonts. Pseudocode with an unknown symbol is kept as an image.
- *SICP* has about 5,000 unknown characters, mostly the joined letters "Th" and "tt". Apple's PDF reader loses the same letters, so the fault is in the file.

### Not covered

- Tables come out as lines of text, not as tables.
- Web links in PDFs were not tried.
- Single words in a code font on their own line become small code blocks.
- Text printed sideways can mix with the page, such as the date stamp on the ResNet paper.

## Speed, size and memory

Measured on the owner's Mac. Times include drawing all figures and formulas.

| Measure | Result |
|---|---|
| Convert the Go programming book, 284 pages | 2.8 s |
| Convert the software design book, 422 pages | 6.4 s |
| Convert the algorithms textbook, 1,313 pages | 17 s |
| Convert *Pro Git*, 501 pages | 8.9 s |
| Start PDFium | 1 to 2 s, once |
| Draw a page at 200 dpi | 5 to 9 ms |
| Saved page image at 200 dpi | 450 KB as PNG |
| App size added | 11 MB |
| Memory | 330 MB to start, up to 2.1 GB for the algorithms textbook |

- **Memory is too high.** The trial keeps every character of the book. P1 must keep only finished blocks and close PDFium after an import.
- **Do not save page images.** 500 pages would take over 200 MB. Draw pages when they are needed, from the stored PDF.

## Broken and protected files

Empty, cut-off and non-PDF files fail with a clear error. So does a PDF that needs a password.

A PDF can also open without a password but forbid copying. PDFium reads it anyway. **Decided:** the app shows these files As printed only. None of the owner's four books has this limit.

## Licences

| Part | Licence |
|---|---|
| go-pdfium 1.22.0 | MIT |
| wazero 1.12.0 | Apache 2.0 |
| PDFium | Apache 2.0 and BSD. Its built-in parts have their own licences |

These licences allow use in this app. The `go-pdfium` module does not include the notices of PDFium and its built-in parts. P1 must collect them, check them and add them to the app.

No second library was tested, because PDFium did not fall short. The faults above come from the files or from our own layout rules. MuPDF is the usual alternative, but its AGPL licence would apply to the whole app.

## Which layout opens first

Open a PDF **As printed** when one of these is true. Otherwise open it in the Book layout. The Aa panel can always change it.

1. More than 1 page in 10 is a scan, or has no text.
2. More than 1 character in 1,000 is unknown.
3. There is more than 1 formula on its own line per 4 pages.

| File | Scans | Unknown per 1,000 | Formulas per page | Opens in |
|---|---|---|---|---|
| A Go programming book | 0% | 0 | 0 | Book |
| A software design book | 0.5% | 0 | 0 | Book |
| A book on performance | 0% | 0.6 | 0 | Book |
| An algorithms textbook | 0.1% | 71 | 1.3 | As printed |
| Pro Git | 0.2% | 0.1 | 0 | Book |
| Think Python | 0% | 0.03 | 0.02 | Book |
| The Time Machine | 0% | 0 | 0 | Book |
| Algorithms | 0% | 0.8 | 0.6 | As printed |
| SICP | 0% | 4.0 | 0.06 | As printed |
| ResNet paper | 0% | 1.2 | 0.2 | As printed |
| The Elements of Euclid | 100% | 0 | 0 | As printed |

**Approved by the owner.** The limits fit all eleven files. The three new books did not need a change to them.

## For P1

1. Look for wrong character maps, not only missing ones. Correct known symbols, and show an image when one stays unknown. Never show a symbol that may be wrong.
2. Use printed frames to separate algorithms side by side.
3. Put tall inline formulas into the sentence as small images.
4. Drop sideways text.
5. Use the visible page box. The pages of the algorithms textbook do not start at zero, and the first run cut its images in the wrong place.
6. Decide what Night does with formula images, which have a white background.
