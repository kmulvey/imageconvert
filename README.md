# Image Convert

[![Build](https://github.com/kmulvey/imageconvert/actions/workflows/build.yml/badge.svg)](https://github.com/kmulvey/imageconvert/actions/workflows/build.yml) [![Release](https://github.com/kmulvey/imageconvert/actions/workflows/release.yml/badge.svg)](https://github.com/kmulvey/imageconvert/actions/workflows/release.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/kmulvey/imageconvert/v2.svg)](https://pkg.go.dev/github.com/kmulvey/imageconvert/v2/pkg/imageconvert)

ImageConvert converts pngs and webps to jpeg and optionally compresses them with jpegoptim. 

## Requirements
- [ImageMagick](https://imagemagick.org/)
- [jpegoptim](https://github.com/tjko/jpegoptim)

## Run
```
imageconvert -compress -log-file processed.log -dir /path/to/images
```
```
imageconvert -compress -threads 1 -depth 2 -resize-threshold "2560x1440" -resize-size "5120x2880" -processed-file processed.log -path /path/to/images -watch
```
```
trimlog -log-file processed.log
```

print help:

`imageconvert -h`

## AVIF copies

Install [libavif](https://github.com/AOMediaCodec/libavif) with an AOM-enabled `avifenc` that supports `-q` and `--no-overwrite`.

```
imageconvert -avif -files photo.jpeg,diagram.png -processed-file avif.log
```

This writes `photo.avif` and `diagram.avif` beside the originals. Existing AVIF files are protected, including with `-force`. Use JPEG or PNG inputs. This mode skips JPEG compression and does not support resizing.
