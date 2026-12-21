package main

import (
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "io"
    "log/slog"
    "net/http"
    "os"
    "path"
    "regexp"
    "strings"

    "github.com/otiai10/opengraph/v2"
    "go.yaml.in/yaml/v4"
)

type CardSection struct {
    Title   string  `yaml:title,omitempty`
    Cards   []Card  `yaml:cards`
}

type Card struct {
    Title   string  `yaml:title,omitempty`
    URL     string  `yaml:url`
    Domain  string  `yaml:domain,omitempty`
    ImgSrc  string  `yaml:imgsrc,omitempty`
    ImgAlt  string  `yaml:imgalt,omitempty`
}


const Name = "link-card"
const Version = "v0.0.2"
const Dirname = "external-cards"
const CardsFilename = "cards.yaml"

func main() {
    if len(os.Args) != 2 {
        PrintUsage()
        os.Exit(1)
    }

    command := os.Args[1]
    if (command == "version"){
        PrintVersion()
        os.Exit(0)
    }

    if strings.HasPrefix(command, "http://") || strings.HasPrefix(command, "https://") {
        url := command
        ProcessURL(url)
        os.Exit(0)
    } else {
        PrintUsage()
        os.Exit(0)
    }
}


func PrintVersion() {
    fmt.Println(Version)
}

func PrintUsage() {
    fmt.Printf(`
%s %s

%s fetches opengraph information from an url and caches it in a card-links.yaml file so Hugo can generate fancy cards from it.

Use it from the same folder than the .md file that will use the card.

More info: https://github.com/rootnode-es/link-card

Usage:
  link-card [url]
  link-card version

Available Commands:
  [url]     Fetches or updates info from the provided url.
            url must start with http:// or https://.
  version   Prints this binary's version and exists.
`, Name, Version, Name)
}

func PrintShortcode(card Card) {
    fmt.Printf(`
You can add this card with the sortcode:

{{< card/external "%s" >}}

Or use a hardcoded version:

{{< card/hardcoded title="%s"
                   url="%s"
                   domain="%s"
                   imgsrc="%s"
                   imgalt="%s" >}}

`, card.URL, card.Title, card.URL, card.Domain, card.ImgSrc, card.ImgAlt)
}

func ProcessURL(url string) {
		//
    slog.Info("Command [url]", "version", Version, "url", url)

    // Prepare the output directory
    basedir, outdir, err_files := PrepareOuputdir(Dirname)
    if err_files != nil {
        slog.Error("Error accessing the output directory", "err", err_files)
        os.Exit(1)
    }

    // Extract domain from URL
    domain, err_domain := ExtractDomain(url)
    if err_domain != nil {
        slog.Warn("Couldn't extract domain, leaving empty")
    }
    slog.Info("Extracted domain", "domain", domain)

    // Fetch OpenGraph headers
    slog.Info("Fetching url", "url", url)
    ogp, err_fetch := opengraph.Fetch(url)
    if err_fetch != nil {
        slog.Error("Error while fetching url", "url", url, "error", err_fetch)
        return;
    }
    //
    title := ogp.Title
    slog.Info("Fetched card info", "title", title, "image", ogp.Image)

    // Fetch Image
    imageFilename := ""
    imageURL, imageAlt, err_image := ProcessImages(ogp.Image)
    if err_image != nil {
        slog.Warn("Leaving image empty", "err", err_image)
    } else {
        //
        if imageAlt == "" {
            slog.Warn("No alt declared in source, leaving empty")
        }
        slog.Info("Fetched image", "imageURL", imageURL, "imageAlt", imageAlt)

        //
        imageFilename = GenerateImageFilename(Dirname, imageURL, domain)
        slog.Info("Downloading", "imageFilename", imageFilename)
        err_download := DownloadImage(imageURL, basedir, imageFilename)
        if err_download != nil {
          slog.Warn("Couldn't fetch the image. Please retry or download it manually", "err", err_download)
        }

    }

    // Storing Data
    card := Card{
      Title: title,
      URL: url,
      Domain: domain,
      ImgSrc: imageFilename,
      ImgAlt: imageAlt,
    }
    cardsFilename := path.Join(outdir, CardsFilename)
    if err_save := SaveCard(cardsFilename, card); err_save != nil {
        slog.Error("Error saving the card", "err", err_save)
        os.Exit(1)
    }

    // TODO: Cleanup
    // Delete images that are no longer in use

    // Output shortcode
    PrintShortcode(card)
}

func PrepareOuputdir(dirname string) (basedir string, outdir string, err error){
    // Grab the working directory
    basedir, err_wd := os.Getwd()
    if err_wd != nil {
      return "", "", err_wd
    }

    // Append the default output folder name
    outdir = path.Join(basedir, dirname)
    err_mkdir := os.MkdirAll(outdir, os.ModePerm)
    if err_mkdir != nil {
      return "", "", err_mkdir
    }

    return basedir, outdir, nil
}

func EncodeHash(url string) (hash string) {
    sha256Hasher := sha256.New()
    sha256Hasher.Write([]byte(url))
    return hex.EncodeToString(sha256Hasher.Sum(nil)[:10])
}

func ExtractDomain(url string) (domain string, err error) {
    domainMatch := regexp.MustCompile(`^https*://([^/]+).*`)
    domainFind := domainMatch.FindStringSubmatch(url)
    if len(domainFind) >= 2 {
        return domainFind[1], nil
    } else {
        return "", errors.New("Couldn't extract domain, leaving empty")
    }
}

func ExtractExtension(imageURL string) (imageExtension string, err error) {
    extensionMatch := regexp.MustCompile(`\.([^\.\?]+)(\?.*)?$`)
    extensionFind := extensionMatch.FindStringSubmatch(imageURL)
    if len(extensionFind) >= 2 {
        return extensionFind[1], nil
    } else {
        return "", errors.New("Couldn't extract extension, leaving empty")
    }
}

func ProcessImages(images []opengraph.Image) (imageURL string, imageAlt string, err error){
    if images != nil && len(images) == 0 {
        return "", "", errors.New("No image declared on source")
    }

    // Selecting the first image, to choose one
    return images[0].URL, images[0].Alt, nil
}

func GenerateImageFilename(dirname string, imageURL string, domain string) (imageFilename string){
    // Hash from the url.
    //
    // We may want to use it in the future outside here.
    // i.e. Delete command with hash as argument.
    hash := EncodeHash(imageURL)

    //
    imageFilename = hash
    if (len(domain) > 0) {
        imageFilename = domain + "-" + imageFilename
    }
    imageExtension, err_extension := ExtractExtension(imageURL)
    if (err_extension == nil && len(imageExtension) > 0) {
        imageFilename = imageFilename + "." + imageExtension
    }
    imageFilename = path.Join(dirname, imageFilename)
    return imageFilename
}


func DownloadImage(imageURL string, basedir string, imageFilename string) (err error) {
    resp, e_get := http.Get(imageURL)
    if e_get != nil {
        return e_get
    }
    defer resp.Body.Close()

    absImageFilename := path.Join(basedir, imageFilename)
    file, e_create := os.Create(absImageFilename)
    if e_create != nil {
        return e_create
    }
    defer file.Close()

    _, e_copy := io.Copy(file, resp.Body)
    if e_copy != nil {
        return e_copy
    }

    return nil
}

func SaveCard(cardsFilename string, card Card) (err error) {
    // Read the existing cards
    sections, err_cards := ReadCards(cardsFilename)
    if err_cards != nil {
        return errors.New("Error reading the cards file")
    }

    exists := false
    for _, itemSection := range sections {
        cardIndex := -1
        for index, itemCard := range itemSection.Cards {
            if itemCard.URL == card.URL {
                exists = true
                cardIndex = index
								break
            }
        }
        if exists {
            itemSection.Cards[cardIndex] = card
        }
    }

    if !exists {
				lastSectionIndex := len(sections)-1
        lastSection := sections[lastSectionIndex]
        lastSection.Cards = append(lastSection.Cards, card)
				sections[lastSectionIndex] = lastSection
    }

    if err_write := WriteCards(cardsFilename, sections); err_write != nil {
        return err_write
    }
    return nil
}

func ReadCards(cardsFilename string) (sections []CardSection, err error) {
    // If the file does not exists, return empty set
    if _, err := os.Stat(cardsFilename); errors.Is(err, os.ErrNotExist) {
				defaultSection := CardSection{
            Title: "Misc",
            Cards: make([]Card, 0),
				}
        return []CardSection{defaultSection}, nil
    }

    // Read the cards file
	  cardsFile, err_read := os.ReadFile(cardsFilename)
    if err_read != nil {
        return nil, err_read
    }

    // Unmarshal
    if err_unmarshal := yaml.Unmarshal(cardsFile, &sections); err_unmarshal != nil {
        return nil, err_unmarshal
    }
    return sections, nil
}

func WriteCards(cardsFilename string, sections []CardSection) (err error) {
    file, err_open := os.OpenFile(cardsFilename, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
    if err_open != nil {
        return err_open
    }
    defer file.Close()

    enc := yaml.NewEncoder(file)

    err_encode := enc.Encode(sections)
    if err_encode != nil {
        return err_encode
    }
    return nil
}
