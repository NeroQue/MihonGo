# Book 2 — Fyne from zero

You build the shell of the reader: a window, a sidebar and a cover grid.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 17 | [Install Fyne and open a window](17-install-and-window.md) | 45 min |
| 18 | [Widgets and events](18-widgets-and-events.md) | 40 min |
| 19 | [Layouts](19-layouts.md) | 45 min |
| 20 | [State and screens](20-state-and-screens.md) | 40 min |
| 21 | [Grids and scrolling](21-grids-and-scrolling.md) | 45 min |
| 22 | [Images and covers](22-images-and-covers.md) | 45 min |
| 23 | [Theme and dialogs](23-theme-and-dialogs.md) | 40 min |
| 24 | [Background work and M0](24-background-and-m0.md) | 45 min |

## Before you start

You need Book 1. You also need a C compiler and graphics headers, because Fyne draws a real window. Lesson 17 installs them for Windows, macOS and Linux.

Run `go env CGO_ENABLED`. It must print `1`. Run `cc --version`; on Windows use `gcc --version`. If either command fails, finish the tool setup in Lesson 17 before you write a widget.

A window that does not open is almost always a setup problem, not a Go problem. Read the first red line in the terminal. It names the missing compiler or header.

## When you finish

You can build a window with a sidebar, a scrolling grid, a theme, a status bar and background work that does not freeze the screen. That is **M0**. Show it to one person and resize the window while a load runs.

## Start

Open [Lesson 17 — Install Fyne and open a window](17-install-and-window.md).
