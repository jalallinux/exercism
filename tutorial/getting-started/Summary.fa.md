# آموزش: شروع کار با Go

منبع: <https://go.dev/doc/tutorial/getting-started> · انگلیسی: [Summary.md](Summary.md) · فهرست: [../README.md](../README.md)

## چه چیزهایی یاد می‌گیری

- ساختن یک ماژول Go با دستور `go mod init`.
- نوشتن و اجرای کوچک‌ترین برنامه‌ی Go.
- استفاده از پکیجی که شخص دیگری نوشته است.
- شناختن دو فایل `go.mod` و `go.sum` و این‌که چه کسی آن‌ها را می‌نویسد.

## پیش‌نیازها

- نصب بودن Go (دستور `go version` یک نسخه چاپ کند). همه‌ی خروجی‌های این صفحه با `go1.27.4` روی لینوکس گرفته شده‌اند.
- یک ویرایشگر متن و یک ترمینال.
- قدم قبلی لازم نیست؛ این اولین قدم است.

## تصویر کلی

```mermaid
flowchart LR
    A[ساخت پوشه] --> B[go mod init]
    B --> C[نوشتن hello.go]
    C --> D[go run .]
    D --> E[افزودن rsc.io/quote]
    E --> F[go mod tidy]
    F --> G[go run .]
```

## قدم به قدم

### گام ۱: ساخت پوشه و ماژول

کد Go داخل یک *ماژول* زندگی می‌کند: پوشه‌ای که یک فایل `go.mod` دارد و آن فایل به کد اسم می‌دهد و وابستگی‌هایش را فهرست می‌کند. بدون این فایل، دستور `go` هیچ چیزی را اجرا نمی‌کند.

پوشه‌ی این قدم در این مخزن `tutorial/getting-started/` است:

```bash
cd tutorial/getting-started
go mod init example/hello
```

```text
go: creating new go.mod: module example/hello
```

فایل `go.mod` تازه فقط دو خط دارد: مسیر ماژول و نسخه‌ی Go.

```text
module example/hello

go 1.27.4
```

مسیر `example/hello` یک اسم نمونه است و برای کدی که کسی قرار نیست آن را import کند کافی است.

### گام ۲: نوشتن برنامه

فایل `hello.go` را بساز:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

سه چیز این فایل را به یک برنامه تبدیل می‌کند:

- خط `package main` می‌گوید این پوشه یک برنامه‌ی اجرایی است، نه کتابخانه.
- خط `import "fmt"` پکیج متن قالب‌دار را از کتابخانه‌ی استاندارد می‌آورد.
- تابع `func main()` نقطه‌ی شروع برنامه است.

### گام ۳: اجرا

دستور `go run .` پکیج پوشه‌ی فعلی را کامپایل و اجرا می‌کند و فایل اجرایی به جا نمی‌گذارد.

```bash
go run .
```

```text
Hello, World!
```

### گام ۴: استفاده از یک پکیج بیرونی

پکیج‌های بیرون از کتابخانه‌ی استاندارد را می‌شود در <https://pkg.go.dev> پیدا کرد. این آموزش از `rsc.io/quote` استفاده می‌کند؛ پکیج کوچکی که چند جمله‌ی معروف برمی‌گرداند.

فایل `hello.go` را این‌طور عوض کن:

```go
package main

import "fmt"

import "rsc.io/quote"

func main() {
	fmt.Println(quote.Go())
}
```

اجرای برنامه در این لحظه خطا می‌دهد، چون وابستگی تازه هنوز در `go.mod` نیامده است:

```text
hello.go:5:8: no required module provides package rsc.io/quote; to add it:
	go get rsc.io/quote
```

### گام ۵: سپردن وابستگی به Go

دستور `go mod tidy` خط‌های import کد را می‌خواند، هر چه کم است دانلود می‌کند و `go.mod` را با کد یکی می‌کند.

```bash
go mod tidy
```

```text
go: finding module for package rsc.io/quote
go: downloading rsc.io/quote v1.5.2
go: found rsc.io/quote in rsc.io/quote v1.5.2
go: downloading rsc.io/sampler v1.3.0
go: downloading golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
```

فایل `go.mod` حالا نسخه‌ی دقیق هر وابستگی را دارد و یک فایل تازه به اسم `go.sum` هم checksum آن‌ها را نگه می‌دارد:

```text
module example/hello

go 1.27.4

require rsc.io/quote v1.5.2

require (
	golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c // indirect
	rsc.io/sampler v1.3.0 // indirect
)
```

عبارت `// indirect` یعنی کد تو مستقیم آن را import نکرده، ولی یکی از وابستگی‌هایت به آن نیاز دارد.

### گام ۶: اجرای دوباره

```bash
go run .
```

```text
Don't communicate by sharing memory, share memory by communicating.
```

## مفاهیم کلیدی

| ⁧معنی | ⁧مفهوم |
| ---: | ---: |
| ⁧درختی از پوشه‌ها با یک `go.mod`؛ واحدی که نسخه می‌گیرد و دانلود می‌شود. | ⁧ماژول (Module) |
| ⁧اسم ماژول (`example/hello`)؛ پیشوند همه‌ی مسیرهای import داخل آن. | ⁧مسیر ماژول (Module path) |
| ⁧یک پوشه از فایل‌های `.go` که اسم `package` یکسان دارند. | ⁧پکیج (Package) |
| ⁧پکیجی که به فایل اجرایی تبدیل می‌شود و باید `func main()` داشته باشد. | ⁧پکیج `package main` |
| ⁧مسیر ماژول، نسخه‌ی Go و نسخه‌ی وابستگی‌های لازم. | ⁧فایل `go.mod` |
| ⁧مقدار checksum هر ماژول دانلودشده، تا یک دانلود نتواند بی‌صدا عوض شود. | ⁧فایل `go.sum` |
| ⁧کامپایل و اجرای پکیج پوشه‌ی فعلی. | ⁧دستور `go run .` |
| ⁧یکی‌کردن `go.mod` و `go.sum` با importهای کد: کم‌ها اضافه و بی‌مصرف‌ها حذف می‌شوند. | ⁧دستور `go mod tidy` |

## مثال‌های بیشتر

### یک بلوک import و چند تابع

شکل رایج این است که importها در یک بلوک بیایند: اول کتابخانه‌ی استاندارد، یک خط خالی، بعد پکیج‌های بیرونی.

```go
package main

import (
	"fmt"

	"rsc.io/quote"
)

func main() {
	fmt.Println(quote.Hello())
	fmt.Println(quote.Glass())
	fmt.Println(quote.Opt())
}
```

```text
Hello, world.
I can eat glass and it doesn't hurt me.
If a program is too slow, it must have a loop.
```

نکته: اسمی که با حرف بزرگ شروع شود exported است؛ برای همین `quote.Go` و `fmt.Println` از بیرون پکیج قابل صدا زدن‌اند.

### ساختن فایل اجرایی واقعی

دستور `go run` فایل اجرایی را دور می‌ریزد. دستور `go build` آن را نگه می‌دارد و اسمش را از آخرین بخش مسیر ماژول می‌گیرد.

```bash
go build
./hello
```

```text
Hello, world.
I can eat glass and it doesn't hurt me.
If a program is too slow, it must have a loop.
```

نکته: دستور `go run` برای زمان توسعه است و خروجی `go build` همان چیزی است که تحویل می‌دهی.

### خواندن آرگومان خط فرمان

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	name := "World"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Printf("Hello, %s!\n", name)
}
```

```bash
go run .
go run . Gopher
```

```text
Hello, World!
Hello, Gopher!
```

نکته: مقدار `os.Args[0]` خود برنامه است و آرگومان‌های واقعی از خانه‌ی یک شروع می‌شوند. این نسخه دیگر `rsc.io/quote` را import نمی‌کند، پس اجرای دوباره‌ی `go mod tidy` خط‌های `require` را از `go.mod` برمی‌دارد.

## پشت صحنه

اتفاق‌هایی که با اجرای `go mod tidy` و بعد `go run .` می‌افتد:

```mermaid
sequenceDiagram
    participant You as تو
    participant Go as دستور go
    participant Proxy as proxy.golang.org
    participant Cache as کش ماژول‌ها
    You->>Go: go mod tidy
    Go->>Go: خواندن importهای فایل‌های go
    Go->>Proxy: کدام نسخه از rsc.io/quote؟
    Proxy-->>Go: نسخه‌ی v1.5.2 و وابستگی‌هایش
    Go->>Cache: ذخیره‌ی ماژول‌های دانلودشده
    Go->>Go: نوشتن go.mod و go.sum
    You->>Go: go run .
    Go->>Cache: خواندن rsc.io/quote v1.5.2
    Go-->>You: کامپایل، اجرا و چاپ خروجی
```

گراف وابستگی نهایی، همان چیزی که `go list -m all` چاپ می‌کند:

```mermaid
flowchart TD
    A[example/hello] --> B[rsc.io/quote v1.5.2]
    B --> C[rsc.io/sampler v1.3.0]
    C --> D[golang.org/x/text]
```

## اشتباه‌های رایج

| ⁧راه‌حل | ⁧علت | ⁧پیام خطا |
| ---: | ---: | ---: |
| ⁧اول `go mod init <path>` را بزن، یا با `cd` وارد پوشه‌ی ماژول شو. | ⁧دستور `go run .` بیرون از یک ماژول اجرا شده است. | ⁧خطای `go: go.mod file not found in current directory or any parent directory` |
| ⁧دستور `go mod tidy` را اجرا کن. | ⁧خط import در کد هست ولی در `go.mod` نیست. | ⁧خطای `no required module provides package rsc.io/quote` |
| ⁧خط import را بردار، یا از آن استفاده کن. | ⁧در Go، import بی‌مصرف خطای کامپایل است، نه هشدار. | ⁧خطای `"os" imported and not used` |
| ⁧خط اول را `package main` بگذار. | ⁧فایل با اسم پکیج دیگری شروع شده، مثل `package hello`. | ⁧خطای `package example/hello is not a main package` |
| ⁧تابع `func main()` را با حرف کوچک تعریف کن. | ⁧تابع `main` نیست یا غلط نوشته شده، مثل `func Main()`. | ⁧خطای `function main is undeclared in the main package` |

## در کار واقعی بک‌اند

- اسم ماژول را از روی مخزنش بگذار (`github.com/acme/billing`)، نه `example/...`. مسیر ماژول همان چیزی است که بقیه با آن کد تو را import می‌کنند.
- هر دو فایل `go.mod` و `go.sum` را کامیت کن. همین دو فایل باعث می‌شوند build روی CI با build روی سیستم خودت یکی باشد.
- دستور `go mod tidy` را در CI اجرا کن و اگر فایلی را عوض کرد، build را رد کن. این کار وابستگی جاافتاده یا بی‌مصرف را زود نشان می‌دهد.
- سرویس به شکل خروجی `go build` تحویل داده می‌شود: یک فایل اجرایی مستقل. برای همین image کانتینر برنامه‌های Go می‌تواند خیلی کوچک باشد.
- هر وابستگی، چه مستقیم و چه `// indirect`، کدی است که در production اجرا می‌شود. فهرست را کوتاه نگه دار و با `govulncheck` بررسی‌اش کن.

## جمع‌بندی

- ماژول یعنی پوشه‌ای با `go.mod`؛ با `go mod init` ساخته می‌شود.
- برنامه‌ی اجرایی یعنی `package main` به‌همراه `func main()`.
- دستور `go run .` کامپایل و اجرا می‌کند و `go build` فایل اجرایی به جا می‌گذارد.
- دستور `go mod tidy` دو فایل `go.mod` و `go.sum` را با importهای کد هماهنگ نگه می‌دارد.

قدم بعدی: [Create a Go module](https://go.dev/doc/tutorial/create-module)
