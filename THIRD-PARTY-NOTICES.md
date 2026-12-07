# Third-party notices

ChatQuay’s original application code is available under the [MIT License](LICENSE).

- GPUI Kit, GPUI Base, GPUI Component and the GPUI pre-release platform crates use Apache-2.0. Their packaged SVG icons are from Lucide. [GPUI Kit source](https://github.com/longbridge/gpui-kit) · [Lucide license](licenses/Lucide.txt)
- The `gpui-kit` and `gpui-kit-design-guides` project skills are distributed under Apache-2.0. [GPUI Kit skills](https://github.com/longbridge/gpui-kit/tree/main/skills) · [Apache-2.0 license](licenses/GPUI-Kit-Apache-2.0.txt)
- Geist and Geist Mono are embedded in the application under the SIL Open Font License 1.1. [Font license](licenses/Geist-OFL.txt) · [Upstream notice](licenses/Geist-LICENSE.txt)
- Source Serif 4 Regular (4.005R) is embedded under the SIL Open Font License 1.1. [Font license](licenses/SourceSerif4-OFL.txt) · [Upstream release](https://github.com/adobe-fonts/source-serif/tree/4.005R)
- RaTeX uses the MIT license. Its bundled KaTeX fonts use the SIL Open Font License 1.1. [RaTeX source](https://github.com/erweixin/RaTeX) · [KaTeX font license](licenses/KaTeX-OFL.txt)
- Mermaid rendering uses mermaid-rs-renderer under the MIT license and resvg under the MIT or Apache-2.0 license. [Mermaid renderer source](https://github.com/1jehuang/mermaid-rs-renderer) · [resvg source](https://github.com/linebender/resvg)
- The SQLite engine is in the public domain. macOS Keychain and Windows Credential Manager are operating-system services. [SQLite copyright](https://www.sqlite.org/copyright.html)
- pnpm, used for developer commands, is distributed under the MIT License. [pnpm license](https://github.com/pnpm/pnpm/blob/main/LICENSE)

Cargo.lock records the exact dependency versions. The package scripts include `dependency-licenses.html` generated against the locked Windows and macOS dependency graph, along with the licenses for the bundled fonts and icons.
