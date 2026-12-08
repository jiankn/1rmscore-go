# 1RM Score for Go

Estimate a one-rep max from a completed set without calling an external API. The module returns seven estimates, the method you selected, and the spread between the smallest and largest results.

```sh
go get github.com/jiankn/1rmscore-go@v0.1.0
```

```go
package main

import (
    "fmt"
    "log"

    rmscore "github.com/jiankn/1rmscore-go"
)

func main() {
    result, err := rmscore.Estimate1RM(100, 5, "kg", rmscore.Epley)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%.2f kg (range %.2f–%.2f kg)\n", result.Value, result.Low, result.High)
}
```

Pass `rmscore.Consensus` to select the median of the seven estimates. The output uses the input unit. A finished single keeps the original weight. Inputs must use `kg` or `lb` and a whole repetition count from 1 to 30. High-repetition sets tend to produce a wider range.

The [online calculator](https://1rmscore.com/) includes a training percentage table. The [methodology](https://1rmscore.com/methodology/) describes the formulas.

MIT licensed.
