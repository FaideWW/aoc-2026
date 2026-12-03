package main

import (
	"fmt"
	"os"

	io "github.com/faideww/aoc-2026/lib"
)

func main() {
	input := io.ReadInputFile(os.Args[1])
	fmt.Printf("%s\n", input)
	lines := io.TrimAndSplit(input)

	squares := countSquares(lines)
	fmt.Printf("squares: %d\n", squares)
	rotatedSquares := countRotatedSquares(lines)
	fmt.Printf("rotated squares: %d\n", rotatedSquares)
}

func countSquares(lines []string) int {
	squares := 0

	for yTop := 0; yTop < len(lines)-1; yTop++ {
		for xLeft := 0; xLeft < len(lines[yTop])-1; xLeft++ {
			if lines[yTop][xLeft] == '.' {
				continue
			}

			for xRight := xLeft + 1; xRight < len(lines[yTop]) && yTop+(xRight-xLeft) < len(lines); xRight++ {
				if lines[yTop][xRight] == '.' {
					continue
				}

				// xLeft, xRight
				sideLen := xRight - xLeft
				if lines[yTop+sideLen][xLeft] == '#' && lines[yTop+sideLen][xRight] == '#' {
					squares++
				}
			}
		}
	}

	return squares
}

type Vec2 struct {
	x int
	y int
}

func (v Vec2) rotCW() Vec2 {
	return Vec2{
		x: -v.y,
		y: v.x,
	}
}

func countRotatedSquares(lines []string) int {
	squares := 0
	for tlY := 0; tlY < len(lines)-1; tlY++ {
		for tlX := 0; tlX < len(lines[tlY])-1; tlX++ {
			if lines[tlY][tlX] == '.' {
				continue
			}

			for trY := tlY; trY < len(lines); trY++ {
				for trX := tlX + 1; trX < len(lines[trY]); trX++ {
					if lines[trY][trX] == '.' || (trY == tlY && trX == tlX) {
						continue
					}
					vecH := Vec2{
						x: trX - tlX,
						y: trY - tlY,
					}

					vecV := vecH.rotCW()

					brX := trX + vecV.x
					brY := trY + vecV.y

					blX := tlX + vecV.x
					blY := tlY + vecV.y

					if brY < len(lines) && brY >= 0 && brX < len(lines[brY]) && brX >= 0 && lines[brY][brX] == '#' &&
						blY < len(lines) && blY >= 0 && blX < len(lines[blY]) && blX >= 0 && lines[blY][blX] == '#' {
						squares++
					}
				}
			}

		}
	}
	return squares
}
