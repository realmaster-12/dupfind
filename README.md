# dupfind

**Find duplicate files in seconds, and clean them up safely.** One small Go program, no dependencies.

[English](#english) | [فارسی](#فارسی)

## English

Photos, downloads and backups pile up as copies. `dupfind` finds files with identical content, even when their names differ, and shows how much space you can get back.

**Why it is fast:** it compares file sizes first, then hashes only the first 64 KB, and only fully hashes (SHA-256) the files that still look identical. All CPU cores are used.

**Why it is safe:** by default it only *reports*. You choose to move or delete, and `-dry-run` shows exactly what would happen. In every group the first path is kept.

### Install
```bash
go install github.com/realmaster_12/dupfind@latest
```
or build it yourself (Go 1.21+):
```bash
git clone https://github.com/realmaster_12/dupfind && cd dupfind
go build -o dupfind        # Windows: go build -o dupfind.exe
```

### Usage
```bash
dupfind ~/Pictures                     # report duplicates
dupfind ~/Pictures ~/Downloads         # search several folders together
dupfind -min 1048576 ~/Videos          # ignore files under 1 MB
dupfind -move ~/dups -dry-run ~/Pictures   # preview moving copies
dupfind -move ~/dups ~/Pictures        # move copies to a review folder
dupfind -delete ~/Pictures             # delete copies (be sure!)
```
Example output:
```
#1  195.3 KB each, 2 copies
  * /photos/trip/IMG_001.jpg
    /backup/IMG_001 (copy).jpg

Scanned 6 files. 1 duplicate group(s), 195.3 KB wasted.
```
`*` marks the copy that is kept.

| Flag | Meaning |
|---|---|
| `-min N` | ignore files smaller than N bytes (default 1) |
| `-move DIR` | move duplicates into DIR |
| `-delete` | delete duplicates |
| `-dry-run` | with `-move` or `-delete`: only show what would happen |
| `-skip-hidden` | skip hidden files and folders (default true) |

Tip: start with `-move`, look at the folder, and delete it yourself when you are happy.

## فارسی

عکس، فایل دانلودی و بکاپ‌ها با هم کپی می‌شن و فضا رو پر می‌کنن. `dupfind` فایل‌هایی رو که محتوای یکسان دارن پیدا می‌کنه، حتی اگه اسمشون فرق کنه، و نشون می‌ده چقدر فضا آزاد می‌شه.

- **سریع:** اول اندازه‌ها مقایسه می‌شن، بعد ۶۴ کیلوبایت اول، و فقط فایل‌های مشکوک کامل هش (SHA-256) می‌شن. از همه‌ی هسته‌های پردازنده استفاده می‌شه.
- **امن:** پیش‌فرض فقط گزارش می‌ده و چیزی تغییر نمی‌کنه. با `-dry-run` می‌بینی چه اتفاقی می‌افته. از هر گروه، فایل اول نگه داشته می‌شه.

مثال: `dupfind -move ~/dups ~/Pictures` کپی‌ها رو به پوشه‌ی `dups` می‌بره تا خودت بررسی کنی.

## License
MIT
