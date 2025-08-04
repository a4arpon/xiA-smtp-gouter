# xiA-SMTP-Gouter

A simple SMTP server written in Go.

## Features
- Listen for incoming emails and store them in a file.
- Publish the emails to a storage service.
- Router Mode - Route the emails to the appropriate storage service after listening.
- Supports SMTP, LMTP, and START

[xia-smtp-go - A simple SMTP server written in Go.](./preview.png)

## Roadmap
- [x] Listener Mode - Listen for incoming emails and store them in a file.
- [ ] Publisher Mode - Publish the emails to a storage service.
- [ ] Router Mode - Route the emails to the appropriate storage service after listening.

## Installation
```bash
wget https://github.com/sia/xia-smtp-go/archive/master.zip
```

## Usage

### Listening Mode
```bash
./xia-smtp-go --mode listen # Default mode
```

### Publisher Mode
```bash
./xia-smtp-go --mode publish
```

### Listener But Router Mode
```bash
./xia-smtp-go --mode louter
```

## License
FUCK IT, I DON'T CARE ABOUT YOUR LICENSE. Just contribute to the project and make it better.
