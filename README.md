# link-card

A tool to display links as cards in Hugo.

## Build

Build with:

```
go get
go build link-card.go
```


## Run

Run as:

```
./link-card https://gohugo.io
2026/12/13 17:24:27 INFO Extracted domain domain=gohugo.io
2026/12/13 17:24:27 INFO Fetching url url=https://gohugo.io
2026/12/13 17:24:27 INFO Fetched card info title="The world's fastest framework for building websites" image="[{URL:https://gohugo.io/featured.png SecureURL: Type: Width:0 Height:0 Alt:}]"
2026/12/13 17:24:27 WARN No alt declared in source, leaving empty
2026/12/13 17:24:27 INFO Fetched image imageURL=https://gohugo.io/featured.png imageAlt=""
2026/12/13 17:24:27 INFO Downloading imageFilename=external-cards/gohugo.io-b968c88c97176f7b37f2.png

You can add this card with the sortcode:

{{< card/external "https://gohugo.io" >}}

Or use a hardcoded version:

{{< card/hardcoded title="The world's fastest framework for building websites"
                   url="https://gohugo.io"
                   domain="gohugo.io"
                   imgsrc="external-cards/gohugo.io-b968c88c97176f7b37f2.png"
                   imgalt="" >}}
```

Ideally, run it from the same folder your md file is in.


## In Hugo

See the `themes` folder for example shortcodes and css that will turn the cached data into fancy cards.

You can use as [themes](https://gohugo.io/hugo-modules/theme-components/) complementing your existing one:

```
theme: ["PaperMod","PaperMod-link-card"]
```
