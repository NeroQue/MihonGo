# What you should see: Fyne lessons

Text output is easy to check. A window is not. This page describes the expected window for each Fyne lesson so you can confirm your UI without guessing.

## Lesson 17 — Install and window

One window titled "Yomu". Size about 800 by 600. Empty content area. Closes cleanly.

## Lesson 18 — Widgets and events

A window with a label and a button. Pressing the button changes the label text. The label updates immediately.

## Lesson 19 — Layouts

A window split into regions: a header at top, a sidebar on the left, content in the middle. Resizing keeps the sidebar width fixed and grows the content.

## Lesson 20 — State and screens

Two screens behind a sidebar. Clicking a sidebar item swaps the content area. The active item is highlighted.

## Lesson 21 — Grids and scrolling

A scrollable grid of placeholder rectangles. Scrolling is smooth. Resizing changes the number of columns.

## Lesson 22 — Images and covers

The grid now shows image thumbnails. A missing image shows a placeholder, not a crash.

## Lesson 23 — Theme and dialogs

A settings button opens a dialog. Changing the theme switches light and dark. Colors update across the whole window.

## Lesson 24 — Background work

A search box. Typing triggers a background task. A spinner shows while it runs. Results appear when it finishes. The window never freezes.

## Tip

If your window looks wrong, check the container order. `NewBorder(top, bottom, left, right, center)` takes five arguments. A nil in the wrong slot shifts everything.