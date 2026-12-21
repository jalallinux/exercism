# آموزش: شروع کار با workspace چندماژولی

منبع: <https://go.dev/doc/tutorial/workspaces> · انگلیسی: [Summary.md](Summary.md) · فهرست: [../README.md](../README.md)

## چه چیزهایی یاد می‌گیری

- معنی workspace: چند ماژول روی دیسک خودت که با هم build می‌شوند، انگار یکی‌اند.
- ساختن فایل `go.work` با `go work init` و `go work use`.
- جایگزین‌شدن نسخه‌ی دانلودشده‌ی یک وابستگی با نسخه‌ی محلی، بدون دست‌زدن به هیچ `go.mod`.
- دیدن وضعیت build بدون workspace با `GOWORK=off`.
- کاری که قبل از انتشار می‌ماند: تگ‌زدن یک release و بالابردن نسخه‌ی وابستگی.

## پیش‌نیازها

- نصب بودن Go. صفحه نسخه‌ی تازه را توصیه می‌کند؛ workspace از Go 1.18 وجود دارد. همه‌ی خروجی‌های این صفحه با `go1.27.4` روی لینوکس گرفته شده‌اند.
- ابزار `git` برای clone کردن سورس وابستگی.
- یک ویرایشگر متن و یک ترمینال.
- قدم‌های قبلی: [getting-started](../getting-started/Summary.fa.md) برای `go mod init` و `go get`، و [create-module](../create-module/Summary.fa.md) برای ماژول کتابخانه‌ای.

## تصویر کلی

برنامه‌ای می‌نویسی که از یک کتابخانه‌ی اینترنتی استفاده می‌کند. بعد می‌خواهی تابعی به همان کتابخانه اضافه کنی و همان لحظه، قبل از انتشار، از آن استفاده کنی. با workspace برنامه به‌جای نسخه‌ی دانلودشده با clone محلی تو build می‌شود.

```mermaid
flowchart LR
    A[ساخت ماژول hello] --> B[go get برای پکیج reverse]
    B --> C[go work init ./hello]
    C --> D[git clone کتابخانه]
    D --> E[go work use ./example/hello]
    E --> F[افزودن reverse.Int به‌صورت محلی]
    F --> G[go run ./hello با کد محلی]
    G --> H[بعداً: تگ release و go get]
```

## قدم به قدم

### گام ۱: ساخت پوشه‌ی workspace

پوشه‌ی workspace فقط جایی است که ماژول‌ها کنار هم قرار می‌گیرند. خودش ماژول نیست.

```bash
mkdir workspace
cd workspace
```

### گام ۲: ساخت ماژول `hello`

این همان برنامه است. پوشه‌ی خودش و `go.mod` خودش را دارد.

```bash
mkdir hello
cd hello
go mod init example.com/hello
```

```text
go: creating new go.mod: module example.com/hello
```

### گام ۳: افزودن وابستگی

دستور `go get` کتابخانه را در module cache دانلود می‌کند و نسخه‌اش را در `go.mod` می‌نویسد.

```bash
go get golang.org/x/example/hello/reverse
```

```text
go: added golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
```

رشته‌ی نسخه روی سیستم تو فرق خواهد داشت: کتابخانه release تگ‌خورده ندارد، برای همین Go از آخرین commit یک نسخه می‌سازد.

### گام ۴: نوشتن و اجرای برنامه

فایل `hello/hello.go` را بساز:

```go
package main

import (
	"fmt"

	"golang.org/x/example/hello/reverse"
)

func main() {
	fmt.Println(reverse.String("Hello"))
}
```

```bash
go run .
```

```text
olleH
```

### گام ۵: ساخت فایل workspace

به پوشه‌ی `workspace/` برگرد. از این‌جا دستور `go` هیچ `go.mod`ی پیدا نمی‌کند، پس نمی‌داند چه چیزی را build کند:

```bash
cd ..
go run ./hello
```

```text
go: go.mod file not found in current directory or any parent directory; see 'go help modules'
```

دستور `go work init` فایل `go.work` را می‌سازد و `hello` را در آن ثبت می‌کند. از این به بعد هر دستور `go` که در این پوشه یا زیرپوشه‌هایش اجرا شود، ماژول‌های ثبت‌شده را ماژول‌های در حال build حساب می‌کند.

```bash
go work init ./hello
```

فایل `go.work`:

```text
go 1.27.4

use ./hello
```

- خط `go 1.27.4`: نسخه‌ای از Go که این فایل برایش نوشته شده است.
- خط `use ./hello`: ماژول داخل آن پوشه یکی از ماژول‌های اصلی workspace است.

```bash
go run ./hello
```

```text
olleH
```

### گام ۶: گرفتن سورس کتابخانه کنار برنامه

برای تغییردادن کتابخانه باید سورسش در پوشه‌ای باشد که بتوانی ویرایشش کنی. پوشه‌ی module cache فقط‌خواندنی است.

```bash
git clone https://go.googlesource.com/example
```

پوشه‌ی clone شده هنوز عضو workspace نیست. برنامه هنوز با نسخه‌ی دانلودشده build می‌شود:

```bash
go list -m all
```

```text
example.com/hello
golang.org/x/example/hello v0.0.0-20250915201037-7f05d217867b
```

### گام ۷: افزودن clone به workspace

دستور `go work use` یک خط `use` دیگر اضافه می‌کند. از این لحظه هر import از `golang.org/x/example/hello/...` به‌جای module cache از پوشه‌ی clone خوانده می‌شود.

```bash
go work use ./example/hello
```

فایل `go.work`:

```text
go 1.27.4

use (
	./example/hello
	./hello
)
```

حالا ببین ماژول از کجا می‌آید: نسخه خالی است و پوشه همان clone خودت است.

```bash
go list -m -f '{{.Path}} {{.Version}} {{.Dir}}' golang.org/x/example/hello
```

```text
golang.org/x/example/hello  /tmp/tmp.0D0sCqfFeJ/workspace/example/hello
```

### گام ۸: افزودن یک تابع به کتابخانه

فایل `example/hello/reverse/int.go` را بساز. این تابع از همان `String` موجود استفاده می‌کند: عدد را متن می‌کند، برعکسش می‌کند و دوباره عدد می‌سازد.

```go
package reverse

import "strconv"

// Int returns the decimal reversal of the integer i.
func Int(i int) int {
	i, _ = strconv.Atoi(String(strconv.Itoa(i)))
	return i
}
```

### گام ۹: استفاده از تابع جدید در برنامه

محتوای `hello/hello.go` را با این عوض کن:

```go
package main

import (
	"fmt"

	"golang.org/x/example/hello/reverse"
)

func main() {
	fmt.Println(reverse.String("Hello"), reverse.Int(24601))
}
```

```bash
go run ./hello
```

```text
olleH 10642
```

تابع `reverse.Int` فقط در clone تو وجود دارد و برنامه همین حالا از آن استفاده می‌کند. فایل `hello/go.mod` هم ویرایش نشده است.

### گام ۱۰: بعداً، اول release و بعد require

ابزار workspace برای زمان توسعه است. بقیه‌ی آدم‌ها و CI پوشه‌ی clone تو را ندارند، پس تغییر باید منتشر شود. صفحه این گام را فقط توضیح می‌دهد و اجرایش نمی‌کند:

- اول تغییر کتابخانه را commit و push کن و یک release تگ بزن (صفحه برای مثال `v0.1.0` را می‌گوید).
- بعد در `hello` همان release را require کن.

```bash
cd hello
go get golang.org/x/example/hello@v0.1.0
```

این تگ فرضی است؛ امروز جواب دستور این است:

```text
go: golang.org/x/example/hello@v0.1.0: invalid version: unknown revision hello/v0.1.0
```

## مفاهیم کلیدی

| ⁧معنی | ⁧مفهوم |
| ---: | ---: |
| ⁧مجموعه‌ای از ماژول‌های محلی که دستور `go` آن‌ها را با هم build می‌کند. | ⁧مفهوم Workspace |
| ⁧فایلی که فهرست آن ماژول‌ها را نگه می‌دارد. با بالا رفتن از پوشه‌ی فعلی پیدا می‌شود. | ⁧فایل `go.work` |
| ⁧افزودن یک پوشه‌ی ماژول به workspace به‌عنوان ماژول اصلی. | ⁧دستورالعمل `use` |
| ⁧ماژولی که کدش را خودت build می‌کنی، در برابر وابستگی دانلودشده. | ⁧ماژول اصلی (Main module) |
| ⁧پوشه‌ی فقط‌خواندنی (`~/go/pkg/mod`) که وابستگی‌های دانلودشده در آن است. | ⁧پوشه‌ی Module cache |
| ⁧متغیر محیطی: مسیر `go.work` فعال؛ مقدار `off` حالت workspace را خاموش می‌کند. | ⁧متغیر `GOWORK` |
| ⁧چک‌سام وابستگی‌هایی از workspace که در `go.sum` هیچ ماژولی نیستند. | ⁧فایل `go.work.sum` |
| ⁧روش قدیمی‌تر برای وصل‌کردن یک وابستگی به پوشه‌ی محلی؛ در `go.mod` یا `go.work` نوشته می‌شود. | ⁧دستورالعمل `replace` |

## مثال‌های بیشتر

### دیدن چیزی که CI می‌بیند

مقدار `GOWORK=off` برای یک دستور workspace را خاموش می‌کند. آن‌وقت برنامه با نسخه‌ی دانلودشده build می‌شود که هنوز `Int` ندارد. از داخل `hello/` اجرا کن:

```bash
GOWORK=off go run .
```

```text
# example.com/hello
./hello.go:10:47: undefined: reverse.Int
```

نکته: سبزبودن build داخل workspace چیزی درباره‌ی build بدون آن نمی‌گوید. قبل از push یک بار با `GOWORK=off` اجرا کن.

### افزودن همه‌ی ماژول‌های زیر یک پوشه

مخزن clone شده چند ماژول دارد. گزینه‌ی `-r` درخت پوشه‌ها را می‌گردد و هر پوشه‌ای را که `go.mod` دارد اضافه می‌کند. ورودی‌هایی که پوشه‌شان دیگر وجود ندارد را هم حذف می‌کند.

```bash
go work use -r .
```

فایل `go.work`:

```text
go 1.27.4

use (
	./example
	./example/hello
	./example/helloserver
	./example/outyet
	./example/ragserver/ragserver
	./example/ragserver/ragserver-genkit
	./example/ragserver/ragserver-langchaingo
	./hello
)
```

نکته: دستور `go work use -r .` سریع‌ترین راه ساختن `go.work` برای مخزن چندماژولی است، ولی همه‌چیز را اضافه می‌کند، چه بخواهی چه نخواهی.

### خواندن و ویرایش `go.work` از داخل اسکریپت

دستور `go work edit` فایل را بدون ویرایشگر تغییر می‌دهد. گزینه‌ی `-json` آن را به شکلی چاپ می‌کند که اسکریپت بتواند بخواند.

```bash
go work edit -json
```

```text
{
	"Go": "1.27.4",
	"Use": [
		{
			"DiskPath": "./example/hello"
		},
		{
			"DiskPath": "./hello"
		}
	]
}
```

همان تغییر مسیر را می‌شود به‌جای `use` با `replace` نوشت:

```bash
go work edit -dropuse ./example/hello -replace golang.org/x/example/hello=./example/hello
go run ./hello
```

```text
go 1.27.4

use ./hello

replace golang.org/x/example/hello => ./example/hello
```

```text
olleH 10642
```

نکته: دستورالعمل `use` پوشه را به ماژولی تبدیل می‌کند که build و تستش می‌کنی؛ `replace` فقط مسیر یک وابستگی را عوض می‌کند. برای کدی که خودت ویرایش می‌کنی `use` بهتر است.

## پشت صحنه

یک import و دو منبع ممکن. فایل `go.work` تعیین می‌کند کدام برنده شود:

```mermaid
sequenceDiagram
    participant U as تو
    participant G as دستور go
    participant W as go.work
    participant L as clone محلی
    participant C as Module cache
    U->>G: go run ./hello
    G->>W: بالا رفتن از پوشه‌ها و پیدا کردن go.work
    W-->>G: use ./hello و ./example/hello
    G->>G: hello پکیج golang.org/x/example/hello/reverse را import می‌کند
    alt ماژول در go.work ثبت شده
        G->>L: خواندن example/hello/reverse
    else GOWORK=off یا ثبت‌نشده
        G->>C: خواندن نسخه‌ی ثبت‌شده در hello/go.mod
    end
    G-->>U: olleH 10642
```

## اشتباه‌های رایج

| ⁧راه‌حل | ⁧علت | ⁧اشتباه یا پیام خطا |
| ---: | ---: | ---: |
| ⁧دستور `go work init ./hello` را اجرا کن؛ `go mod tidy` را داخل پوشه‌ی خود ماژول بزن. | ⁧اجرای `go run ./hello` در پوشه‌ی workspace قبل از ساخته‌شدن `go.work` (یا با `GOWORK=off`). دستور `go mod tidy` هم همان‌جا همین پیام را می‌دهد، چون فقط روی یک ماژول کار می‌کند. | ⁧خطای `go: go.mod file not found in current directory or any parent directory; see 'go help modules'` |
| ⁧ماژول‌ها را با `go work use <dir>` اضافه کن. | ⁧اجرای دوباره‌ی `go work init`. | ⁧خطای `go: .../workspace/go.work already exists` |
| ⁧همان دستور `go work use` پیشنهادی را اجرا کن. | ⁧ساختن ماژولی که زیر پوشه‌ی workspace است ولی در فهرست نیست. | ⁧خطای `directory example/hello is contained in a module that is not one of the workspace modules listed in go.work. You can add the module to the workspace using: go work use example/hello` |
| ⁧اسم ماژول‌ها را بده: `go build ./hello/... ./example/hello/...`. | ⁧اجرای `go build ./...` در ریشه‌ی workspace. خود ریشه داخل هیچ ماژولی نیست. | ⁧خطای `pattern ./...: directory prefix . does not contain modules listed in go.work or their selected dependencies` |
| ⁧موقع توسعه داخل workspace بساز؛ برای بقیه کتابخانه را release کن و `go get` بزن. | ⁧ساختن بدون workspace، که نسخه‌ی دانلودشده را به کار می‌برد. | ⁧خطای `undefined: reverse.Int` |
| ⁧مسیر را درست کن، یا با `go work use -r .` ورودی‌های مرده را پاک کن. | ⁧پوشه‌ای که در `go.work` ثبت شده جابه‌جا یا حذف شده است. | ⁧خطای `go: cannot load module example/hello listed in go.work file: open example/hello/go.mod: no such file or directory` |
| ⁧مسیر را بررسی کن؛ نسبت به جایی است که دستور را اجرا می‌کنی. | ⁧اجرای `go work use` روی پوشه‌ای که وجود ندارد. | ⁧خطای `go: directory missing does not exist` |
| ⁧دستور `go work use` را بدون ورودی اجرا کن؛ خط نسخه را بالا می‌برد. | ⁧خط `go` در `go.work` قدیمی‌تر از خط `go` یکی از ماژول‌هاست. | ⁧خطای `go: module hello listed in go.work file requires go >= 1.27.4, but go.work lists go 1.10; to download and use go 1.27.4: go work use` |
| ⁧اول release را تگ بزن و push کن. اسم تگ برای ماژولی که در زیرپوشه است این شکلی است: `hello/v0.1.0`. | ⁧اجرای `go get` برای تگی که هنوز push نشده است. | ⁧خطای `go: golang.org/x/example/hello@v0.1.0: invalid version: unknown revision hello/v0.1.0` |

## در کار واقعی بک‌اند

- حالت معمول: یک سرویس و یک کتابخانه‌ی مشترک (کلاینت auth، لاگ، تایپ‌های تولیدشده‌ی API) در دو ماژول جدا هستند و یک فیچر هر دو را تغییر می‌دهد. با workspace هر دو طرف را قبل از هر تگی می‌نویسی و تست می‌کنی.
- قبل از workspace این کار با `replace` در `go.mod` سرویس انجام می‌شد و دیر یا زود یک `replace => ../mylib` کامیت می‌شد و CI را می‌شکست. فایل `go.work` این تغییر محلی را بیرون از `go.mod` نگه می‌دارد.
- فایل `go.work` را شخصی حساب کن، مثل تنظیمات ویرایشگر: بیشتر تیم‌ها `go.work` و `go.work.sum` را در `.gitignore` می‌گذارند. اگر `go.work` کامیت شود، build هر کسی که مخزن را clone می‌کند عوض می‌شود. استثنای رایج monorepo چندماژولی است که همه‌ی ماژول‌هایش همیشه با هم ساخته می‌شوند.
- بیلدهای CI و Docker باید با `GOWORK=off` هم کار کنند. این ثابت می‌کند هر `go.mod` به‌تنهایی کامل است و هیچ کدی به تغییر منتشرنشده تکیه ندارد.
- دستور `go work sync` نسخه‌های وابستگی workspace را به `go.mod` ماژول‌ها برمی‌گرداند. روی همان workspace هشت‌ماژولی بالا، `go.mod` و `go.sum` چهار ماژول را ویرایش کرد؛ پس بعد از آن `git diff` را بخوان.
- ترتیب یک تغییر بین دو ماژول: اول کتابخانه merge و تگ می‌شود، بعد سرویس تگ جدید را `go get` می‌کند، بعد سرویس merge می‌شود. کار workspace فقط کوتاه‌کردن چرخه‌ی قبل از این مرحله است.

## جمع‌بندی

- مفهوم workspace یعنی یک فایل `go.work` با فهرست ماژول‌های محلی؛ دستور `go` با بالا رفتن از پوشه‌ی فعلی پیدایش می‌کند.
- دستور `go work init <dir>` فایل را می‌سازد، `go work use <dir>` یک ماژول اضافه می‌کند و `go work use -r .` همه را.
- ماژولی که با `use` ثبت شده جای نسخه‌ی دانلودشده‌ی همان مسیر را می‌گیرد؛ `go.mod` دست‌نخورده می‌ماند.
- مقدار `GOWORK=off` همان build را نشان می‌دهد که بقیه می‌گیرند.
- انتشار هنوز به یک release تگ‌خورده و `go get` همان تگ نیاز دارد.

صفحه آموزش بعدی‌ای معرفی نمی‌کند. مرجع بقیه‌ی جزئیات: <https://go.dev/ref/mod#workspaces>

قبلی: [Create a Go module](../create-module/Summary.fa.md)
