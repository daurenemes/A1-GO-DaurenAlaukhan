# Assignment 1. Library loans in Go

Open this folder in a terminal with Go 1.26 or later. Read the assignment brief before editing.

1. Implement the missing parts of catalog/catalog.go and main.go.
2. Run `go test -v ./...`. The five supplied checks fail until you implement the missing behavior. They cover only part of the brief.
3. Run `go run .` and compare all 16 lines with expected.txt. The program must calculate the results. Do not read the expected output as input.
4. Run `    ` and repeat the checks. Keep the supplied tests in your submission.

## Student notes

Replace these prompts with your own answers in English.

- Name: Dauren Alaukhan. Group: SE-2519. Repository: https://github.com/daurenemes/A1-GO-DaurenAlaukhan.
- Run the program with go run .. Run the supplied checks with go test -v ./... .
- The slice keeps books in arrival order so the program can print them consistently. The map provides direct lookup from an ID to a slice position.
- The map lookup returns a separate ok boolean. This distinguishes an absent ID from a valid ID whose position is zero.
- defer fmt.Println("CLOSED") is registered first and defer printSummary(&c) second. Deferred calls run in reverse order, so the summary prints before CLOSED. The pointer argument is evaluated when the defer is registered, but the summary reads the catalog later, when the deferred function runs, and therefore sees the final state.
- Additional check 1: add ID 5 titled Piranesi, then borrow it for 31 days. Expected INVALID_DAYS; observed INVALID_DAYS.
- Additional check 2: add ID 5 titled Piranesi, borrow it for 2 days, then return it. Expected OK, then OK, with the book available; observed OK, then OK, and LoanDays was 0.
- Sources: the assignment brief and starter tests. AI assistance: ChatGPT helped understand this task more deeply.