# Emirati Oil

Solution for the "Emirati Oil" task — calculate the maximum volume of oil that can be stored between ground levels (a variant of the trapping rain water problem).

## Algorithm

Uses the **left-right max** approach in O(n) time and O(n) memory:

1. Compute `leftMax[i]` — tallest bar to the left of each point
2. Compute `rightMax[i]` — tallest bar to the right of each point
3. For each column, oil = `min(leftMax[i], rightMax[i]) - levels[i]`

## Run

```bash
go run oil.go
```

## Tests

```bash
go test -v
```

22 test cases covering: PDF examples, edge cases (empty, single element, flat surface), and various terrain shapes (V-shape, zigzag, deep/wide pits, multiple lakes).

## Benchmark

```bash
go test -bench . -benchmem
```

## TUI Visualizer

Step-by-step visualization of the algorithm using [Bubble Tea](https://github.com/charmbracelet/bubbletea).

```bash
go run ./cmd/visualize/

# or with custom levels
go run ./cmd/visualize/ 5 1 2 1 5
```

Controls: `h`/`l` (vim-style navigation), `q` (quit).

### Computing leftMax

![leftMax phase](assets/image1.png)

### Computing rightMax

![rightMax phase](assets/image2.png)

### Filling oil

![fill phase](assets/image3.png)

### Result

![done phase](assets/image4.png)
