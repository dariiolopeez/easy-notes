[![Stargazers][stars-shield]][stars-url]
[![Issues][issues-shield]][issues-url]
[![MIT License][license-shield]][license-url]
[![Release][release-shield]][release-url]
[![LinkedIn][linkedin-shield]][linkedin-url]

<p align="center">
  <img src="assets/logo.png" alt="easy-notes" width="500" />
</p>

## Getting Started

A minimalist terminal note-taking app built with Go.

This project started when I decided to learn Go, but I left the first version to AI and I didn't understand anything. This version is made entirely by me (I only use AI to understand Go concepts), adapting it to my personal usage. If you like it, don't hesitate to leave a **star**, and also if you find any bug, open an `Issue`.

## Installation

Download the pre-compiled binary for your OS from the [Releases](https://github.com/dariiolopeez/easy-notes/releases) page, or install it with Go:

Make sure you have [Go](https://go.dev/) installed, then either install it directly:

```bash
go install github.com/dariiolopeez/easy-notes/cmd/easy-notes@latest
```

Or clone the repository and build the binary:

```bash
git clone https://github.com/dariiolopeez/easy-notes.git
cd easy-notes
go build -o easy-notes ./cmd/easy-notes
```

## Usage

<p align="center">
  <img src="assets/preview.png" alt="easy-notes preview" width="550" />
</p>

Run the compiled binary from your terminal:

```bash
./easy-notes
```

Navigate between `notes`, `config` and `exit` using the arrow keys. You are able to edit your *max notes* preference, and can also toggle *delete confirmation*. Before leaving the app, you can save your notes to **disk** and bring them back when you open it later.

## Built With

* [bubbletea](https://github.com/charmbracelet/bubbletea) - The TUI framework used
* [lipgloss](https://github.com/charmbracelet/lipgloss) - Styling

## Contributing

Issues are welcome. Because this is a personal project about learning Go,
I prefer struggling trying to change the app.

## License

[LICENSE](LICENSE)

[stars-shield]: https://img.shields.io/github/stars/dariiolopeez/easy-notes.svg?style=for-the-badge
[stars-url]: https://github.com/dariiolopeez/easy-notes/stargazers
[issues-shield]: https://img.shields.io/github/issues/dariiolopeez/easy-notes.svg?style=for-the-badge
[issues-url]: https://github.com/dariiolopeez/easy-notes/issues
[license-shield]: https://img.shields.io/github/license/dariiolopeez/easy-notes.svg?style=for-the-badge
[license-url]: https://github.com/dariiolopeez/easy-notes/blob/main/LICENSE
[linkedin-shield]: https://img.shields.io/badge/-LinkedIn-black.svg?style=for-the-badge&logo=linkedin&colorB=555
[linkedin-url]: https://linkedin.com/in/dariiolopeez
[release-shield]: https://img.shields.io/github/v/release/dariiolopeez/easy-notes.svg?style=for-the-badge
[release-url]: https://github.com/dariiolopeez/easy-notes/releases
