# آموزش: ساختن یک ماژول Go

منبع: <https://go.dev/doc/tutorial/create-module> · انگلیسی: [Summary.md](Summary.md) · فهرست: [../README.md](../README.md)

## چه چیزهایی یاد می‌گیری

- فرق ماژول کتابخانه‌ای با برنامه: نه `package main` دارد و نه `func main()`.
- شروع یک ماژول با مسیری که شبیه مسیر واقعی است.
- نوشتن تابعی که پکیج‌های دیگر بتوانند صدایش بزنند (اسم exported).
- کار عملگر `:=` و تابع `fmt.Sprintf`.
- بررسی کتابخانه‌ای که نمی‌شود مستقیم اجرایش کرد.

## پیش‌نیازها

- نصب بودن Go. همه‌ی خروجی‌های این صفحه با `go1.27.4` روی لینوکس گرفته شده‌اند.
- یک ویرایشگر متن و یک ترمینال.
- قدم قبلی: [getting-started](../getting-started/Summary.fa.md)، برای آشنایی با `go mod init` و `go run`.

## تصویر کلی

این صفحه بخش اول از هفت بخش است. این‌جا فقط کتابخانه ساخته می‌شود؛ برنامه‌ای که آن را صدا می‌زند در صفحه‌ی بعد می‌آید.

```mermaid
flowchart LR
    A[ساخت پوشه‌ی greetings] --> B[go mod init example.com/greetings]
    B --> C[نوشتن greetings.go]
    C --> D[package greetings]
    D --> E[تابع exported به اسم Hello]
    E --> F[go build و go vet]
    F --> G[صفحه‌ی بعد: صدا زدن از یک ماژول دیگر]
```

## قدم به قدم

### گام ۱: ساخت پوشه

ماژول یک پوشه است، پس کتابخانه پوشه‌ی خودش را می‌خواهد. در این مخزن آن پوشه `tutorial/create-module/` است؛ خود آموزش اسمش را `greetings` می‌گذارد.

```bash
mkdir greetings
cd greetings
```

### گام ۲: شروع ماژول

دستور `go mod init` فایل `go.mod` را می‌سازد. ورودی‌اش مسیر ماژول است: همان اسمی که کدهای دیگر در خط `import` می‌نویسند. اگر ماژول منتشر شود، این مسیر باید نشانی‌ای باشد که ابزارهای Go بتوانند از آن دانلودش کنند؛ در عمل یعنی نشانی مخزن.

```bash
go mod init example.com/greetings
```

```text
go: creating new go.mod: module example.com/greetings
```

فایل ساخته‌شده فعلاً فقط مسیر ماژول و نسخه‌ی Go را دارد:

```text
module example.com/greetings

go 1.27.4
```

وابستگی‌ها بعداً با نسخه‌ی دقیق به همین فایل اضافه می‌شوند. همین است که build را تکرارپذیر می‌کند.

### گام ۳: نوشتن کد کتابخانه

فایل `greetings.go` را بساز:

```go
package greetings

import "fmt"

// Hello returns a greeting for the named person.
func Hello(name string) string {
	// Return a greeting that embeds the name in a message.
	message := fmt.Sprintf("Hi, %v. Welcome!", name)
	return message
}
```

خط به خط:

- خط `package greetings` اسم پکیج را می‌گذارد. چون `main` نیست، این پوشه کتابخانه است.
- امضای `func Hello(name string) string` یک `string` می‌گیرد و یک `string` برمی‌گرداند. نوع بعد از اسم می‌آید.
- اسم `Hello` با حرف بزرگ شروع شده، پس exported است: کد پکیج‌های دیگر اجازه دارد صدایش بزند.
- عبارت `message := ...` در یک حرکت متغیر را تعریف و مقداردهی می‌کند. نوع را Go از سمت راست تشخیص می‌دهد.
- تابع `fmt.Sprintf` از یک قالب و چند مقدار، رشته می‌سازد. نشانه‌ی `%v` یعنی «مقدار، به شکل پیش‌فرضش». این تابع برخلاف `Println` چیزی چاپ نمی‌کند؛ متن را برمی‌گرداند.

شکل بلند همان خط `:=` این است:

```go
var message string
message = fmt.Sprintf("Hi, %v. Welcome!", name)
```

### گام ۴: بررسی بدون اجرا

کتابخانه `main` ندارد، پس `go run .` آن را قبول نمی‌کند:

```text
package example.com/greetings is not a main package
```

به جایش از `go build` و `go vet` استفاده کن. دستور `go build` روی کتابخانه فقط کامپایل‌شدن کد را می‌سنجد و فایلی نمی‌سازد؛ دستور `go vet` دنبال کد مشکوک می‌گردد. اگر همه‌چیز درست باشد هیچ‌کدام چیزی چاپ نمی‌کنند.

```bash
go build
go vet ./...
```

اجرای واقعی در صفحه‌ی بعد است، جایی که ماژول دوم `Hello` را صدا می‌زند.

## مفاهیم کلیدی

| ⁧معنی | ⁧مفهوم |
| ---: | ---: |
| ⁧هر پکیجی که اسمش `main` نباشد؛ فقط import می‌شود و اجرا نمی‌شود. | ⁧پکیج کتابخانه‌ای |
| ⁧اسم ماژول و نشانی دانلود آن (`example.com/greetings`). | ⁧مسیر ماژول (Module path) |
| ⁧اسمی که با حرف بزرگ شروع می‌شود و بیرون از پکیجش دیده می‌شود. | ⁧اسم exported |
| ⁧اسمی که با حرف کوچک شروع می‌شود و فقط داخل پکیج خودش دیده می‌شود. | ⁧اسم unexported |
| ⁧تعریف کوتاه متغیر: تعریف و مقداردهی با هم، با تشخیص خودکار نوع. فقط داخل تابع. | ⁧عملگر `:=` |
| ⁧قالب‌بندی چند مقدار در یک رشته و برگرداندن آن. | ⁧تابع `fmt.Sprintf` |
| ⁧نشانه‌ی قالب برای شکل پیش‌فرض یک مقدار. | ⁧نشانه‌ی `%v` |
| ⁧کامنتی درست بالای یک تعریف که با اسم همان تعریف شروع می‌شود؛ `go doc` نشانش می‌دهد. | ⁧کامنت مستندات (Doc comment) |

## مثال‌های بیشتر

### خواندن مستندات خودت

کامنت بالای `Hello` تزئینی نیست. ابزارهای Go آن را به مستندات تبدیل می‌کنند.

```bash
go doc Hello
```

```text
package greetings // import "example.com/greetings"

func Hello(name string) string
    Hello returns a greeting for the named person.
```

نکته: کامنتی که با اسم تابع شروع شود مستندات همان تابع است، هم روی سیستم خودت و هم در pkg.go.dev.

### تابع کمکی خصوصی و یک صدازننده در همان ماژول

یک ماژول می‌تواند چند پکیج داشته باشد. این‌جا `Hello` از یک تابع کمکی unexported استفاده می‌کند و یک پکیج `main` زیر `cmd/hello` تابع `Hello` را صدا می‌زند.

فایل `greetings.go`:

```go
package greetings

import "fmt"

// Hello returns a greeting for the named person.
func Hello(name string) string {
	return format("Hi", name)
}

// format is unexported: only code inside package greetings can call it.
func format(prefix, name string) string {
	return fmt.Sprintf("%v, %v. Welcome!", prefix, name)
}
```

فایل `cmd/hello/main.go`:

```go
package main

import (
	"fmt"

	"example.com/greetings"
)

func main() {
	fmt.Println(greetings.Hello("Gladys"))
}
```

```bash
go run ./cmd/hello
go list ./...
```

```text
Hi, Gladys. Welcome!
example.com/greetings
example.com/greetings/cmd/hello
```

صدا زدن `greetings.format("Hi", "Gladys")` از داخل `main` کامپایل نمی‌شود:

```text
cmd/hello/main.go:10:24: name format not exported by package greetings
```

نکته: مسیر import هر پکیج برابر است با مسیر ماژول به‌اضافه‌ی پوشه‌ی آن، و حرف کوچک اول اسم تنها «private» زبان Go است.

### سه نشانه، یک مقدار

```go
package greetings

import "fmt"

// Describe shows how three format verbs print the same value.
func Describe(name string) string {
	return fmt.Sprintf("%v | %q | %T", name, name, name)
}
```

خروجی، وقتی از همان برنامه‌ی `cmd/hello` با `"Gladys"` صدا زده شود:

```text
Gladys | "Gladys" | string
```

نکته: نشانه‌ی `%v` شکل پیش‌فرض است، `%q` گیومه می‌گذارد (در لاگ به کار می‌آید، چون رشته‌ی خالی بدون گیومه دیده نمی‌شود) و `%T` نوع را چاپ می‌کند.

## پشت صحنه

پکیج‌ها داخل ماژول‌اند و حرف اول هر اسم تعیین می‌کند چه کسی آن را می‌بیند:

```mermaid
flowchart TD
    subgraph M[ماژول example.com/greetings]
        GM[go.mod]
        subgraph P1[package greetings]
            H[Hello - exported]
            F[format - unexported]
            H --> F
        end
        subgraph P2[package main در cmd/hello]
            MAIN[main]
        end
    end
    MAIN -->|مجاز| H
    MAIN -.->|خطای کامپایل| F
```

## اشتباه‌های رایج

| ⁧راه‌حل | ⁧علت | ⁧اشتباه یا پیام خطا |
| ---: | ---: | ---: |
| ⁧با `go build` و `go vet` بررسی‌اش کن؛ اجرا فقط از راه یک پکیج `main`. | ⁧اجرای `go run .` روی کتابخانه. | ⁧خطای `package example.com/greetings is not a main package` |
| ⁧مسیر را بده: `go mod init example.com/greetings`. | ⁧اجرای `go mod init` بدون ورودی. | ⁧خطای `go: cannot determine module path for source directory ... (outside GOPATH, module path must be specified)` |
| ⁧کاری لازم نیست؛ اگر مسیر غلط است خود `go.mod` را ویرایش کن. | ⁧اجرای دوباره‌ی `go mod init`. | ⁧خطای `go: .../greetings/go.mod already exists` |
| ⁧اسم را با حرف بزرگ شروع کن، یا یک تابع exported را صدا بزن. | ⁧پکیج دیگری یک اسم با حرف کوچک را صدا زده است. | ⁧خطای `name format not exported by package greetings` |
| ⁧بیرون از تابع بنویس `var message = "Hi"`. | ⁧استفاده از `:=` در سطح پکیج. | ⁧خطای `syntax error: non-declaration statement outside function body` |
| ⁧متغیر را استفاده کن یا حذفش کن. | ⁧متغیر محلی‌ای که هیچ‌جا خوانده نمی‌شود. | ⁧خطای `declared and not used: message` |
| ⁧برای مقداردهی از `=` استفاده کن. | ⁧استفاده از `:=` روی متغیری که از قبل هست. | ⁧خطای `no new variables on left side of :=` |
| ⁧خط `return message` را اضافه کن. | ⁧تابع قول `string` داده ولی چیزی برنمی‌گرداند. | ⁧خطای `missing return` |
| ⁧هر پوشه فقط یک اسم پکیج. | ⁧دو اسم `package` متفاوت در یک پوشه. | ⁧خطای `found packages greetings (greetings.go) and hello (other.go)` |
| ⁧از `%v` یا `%s` استفاده کن و `go vet` را اجرا کن. | ⁧نشانه‌ی قالب با نوع مقدار نمی‌خواند. دستور `go build` رد می‌شود و فقط `go vet` خبر می‌دهد. | ⁧خطای `fmt.Sprintf format %d has arg name of wrong type string` |

## در کار واقعی بک‌اند

- مسیر ماژول یک قرارداد عمومی است. نشانی مخزن را بگذار (`github.com/acme/greetings`)؛ عوض‌کردنش در آینده کد همه‌ی استفاده‌کننده‌ها را می‌شکند.
- اسم‌های exported همان API تو هستند. همه‌چیز را unexported شروع کن و فقط چیزی را بزرگ بنویس که صدازننده لازم دارد: اضافه‌کردن به API ساده است، ولی برداشتن از آن breaking change است.
- مقدار برگردان، چاپ نکن. تابع `Hello` رشته برمی‌گرداند و خروجی‌دادن را به صدازننده می‌سپارد؛ برای همین می‌شود تستش کرد و در HTTP handler، در CLI یا در worker صف از آن استفاده کرد.
- چیدمان معمول یک سرویس همین است: یک ماژول با چند پکیج کتابخانه‌ای و پکیج‌های `main` لاغر زیر `cmd/<name>`، درست مثل مثال دوم. پکیج‌هایی که بیرونی‌ها نباید import کنند زیر `internal/` می‌روند.
- دستور `go vet ./...` را در CI اجرا کن. ردیف آخر جدول بالا بدون خطا کامپایل می‌شود و یک پیام یا لاگ خراب را به production می‌برد.
- برای هر اسم exported کامنت مستندات بنویس. ویرایشگر، `go doc` و pkg.go.dev همین را به برنامه‌نویس بعدی نشان می‌دهند.

## جمع‌بندی

- کتابخانه پکیجی است با هر اسمی جز `main`؛ تابع `func main()` ندارد و مستقیم اجرا نمی‌شود.
- دستور `go mod init <module path>` ماژول را شروع می‌کند؛ بقیه با همین مسیر آن را import می‌کنند.
- حرف بزرگ اول یعنی exported و حرف کوچک یعنی خصوصی برای همان پکیج.
- عملگر `:=` داخل تابع تعریف و مقداردهی می‌کند؛ تابع `fmt.Sprintf` متن قالب‌بندی‌شده را برمی‌گرداند.
- دستورهای `go build` و `go vet` کتابخانه را بررسی می‌کنند؛ اجرا یک صدازننده می‌خواهد.

قبلی: [Get started with Go](../getting-started/Summary.fa.md) · بعدی: [Getting started with multi-module workspaces](../workspaces/Summary.fa.md)
