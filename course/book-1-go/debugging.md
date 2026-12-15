# Debugging: read the error, then fix one thing

**Time:** 30 min

This is not a numbered lesson. Read it when you are stuck.

## What you learn

How to read a Go error message and how to find the line that caused it.

## Step 1: read the first line

Go prints the file, the line and the column:

```
./main.go:12:5: undefined: foo
```

The first error is the real one. Fix it before you read the rest.

## Step 2: read the type

- `undefined: X` — the name does not exist in this scope.
- `cannot use X as type Y` — wrong type at a call or assignment.
- `imported and not used` — remove the import.
- `missing return` — a function promised a value and did not give one.

## Step 3: reproduce small

Copy the failing code into a new file with only the lines that matter. Run it with `go run`. When it fails the same way, you have a small example. Fix the small example, then move the fix back.

## Step 4: print, do not guess

Add one `fmt.Println` at a time. Print the value and its type:

```
fmt.Printf("value=%v type=%T\n", x, x)
```

Remove the prints when the bug is fixed.

## Step 5: use the race detector

```
go test -race ./...
```

A data race is a bug even when the program seems to work.

## Check

- You can name the file and line of the last error you fixed.
- You fixed one thing at a time, not three.