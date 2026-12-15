# Using the standard library docs

**Time:** 20 min

You will not memorize the standard library. You will look it up. This lesson shows how.

## `go doc`

```
go doc fmt.Println
go doc os.ReadFile
go doc encoding/json.MarshalIndent
```

The output shows the signature and a short description. Run it in your project folder so Go knows the module.

## pkg.go.dev

Open https://pkg.go.dev and search. Each package page lists its types, functions and examples. The examples are runnable in the browser.

## Your turn

1. Run `go doc strconv.Atoi`. **Check:** you see the signature and a one-line description.
2. Find `filepath.Join` on pkg.go.dev. **Check:** you can state what it does and what it returns.
3. Look up `sync.Mutex`. **Check:** you can name its two methods.

## If it fails

- **`go doc: no such symbol`:** check the capitalization. Exported names start with a capital letter.
- **No internet:** use `go doc` offline. It reads the installed Go toolchain.