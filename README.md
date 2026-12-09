# inventory

A small HTTP service that keeps a list of items in memory. It exists as a sample repository for
trying out automated pull request review: the code is short, has tests, and its pull requests are
written to contain things a reviewer should catch.

## Run

```sh
go run .
curl -s -X POST localhost:8080/items -d '{"name":"bolt","quantity":40}'
curl -s localhost:8080/items
```

## API

| Method and path | Body | Answer |
|---|---|---|
| `GET /items` | | all items, sorted by name |
| `POST /items` | `{"name": "...", "quantity": 0}` | the stored item, `201` |
| `POST /items/import` | CSV, one `name,quantity` per line | `{"imported": n}` |

Names are unique and not empty; a quantity is never negative.

## Test

```sh
go test ./...
```
