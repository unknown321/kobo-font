PRODUCT=kobo-font
GOOS=linux
GOARCH=amd64
NAME=$(PRODUCT)-$(GOOS)-$(GOARCH)$(EXT)
EXT=
ifeq ($(GOOS),windows)
	override EXT=.exe
endif

build:
	CGO_ENABLED=0 \
				GOOS=$(GOOS)\
				GOARCH=$(GOARCH) \
				go build -trimpath \
				-buildvcs=true \
				-o $(NAME)

release:
	$(MAKE) GOOS=windows build
	$(MAKE) GOOS=linux build

.DEFAULT_GOAL=release