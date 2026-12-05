# Third-party notices

ChatQuay's original application code is licensed under the [MIT License](LICENSE).

The development scripts run with [Node.js](https://github.com/nodejs/node/blob/main/LICENSE) and [pnpm](https://github.com/pnpm/pnpm/blob/main/LICENSE). Both tools use the MIT license and have their own third-party notices.

ChatQuay dynamically links Qt Core, Gui, Network, SQL, QML, Quick, Quick Shapes and Quick Controls. It loads the Qt Quick Effects module for popup shadows and the Qt SQLite and platform plugins. Copyright belongs to The Qt Company Ltd. and the other Qt contributors. These Qt modules are available under commercial terms or the applicable open-source terms, including GNU LGPL version 3. This repository includes the [LGPL version 3](licenses/LGPL-3.0.txt) and the incorporated [GPL version 3](licenses/GPL-3.0.txt). Qt Test and Linguist Tools are development tools.

Qt includes third-party components such as the Markdown parser and, depending on the kit, SQLite, font, compression and image libraries. SQLite is in the public domain. The exact component versions and notices depend on the Qt SDK used to build a distribution. Preserve that SDK's notices and those of other bundled libraries. Qt's installed software bills of materials are available in recent SDKs under `share/qt/sbom` or `sbom`.

For binary redistribution using open-source Qt, retain the applicable notices and license texts, provide the corresponding library source as required and allow recipients to replace the shared libraries. Source packages are available from the [Qt source archive](https://download.qt.io/archive/qt/). See [Qt licensing](https://doc.qt.io/qt-6/licensing.html) and [third-party components in Qt](https://doc.qt.io/qt-6/licenses-used-in-qt.html).

macOS Keychain and Windows Credential Manager are operating-system services. Compiler runtimes retain the terms of their respective toolchains.

ChatQuay embeds Geist and Geist Mono from the [Geist 1.8.0 distribution](https://github.com/vercel/geist-font/tree/1.8.0), distributed under the SIL Open Font License 1.1. The upstream copyright and license notices are included in [Geist-OFL.txt](licenses/Geist-OFL.txt) and [Geist-LICENSE.txt](licenses/Geist-LICENSE.txt).

ChatQuay uses [MD4C 0.5.2](https://github.com/mity/md4c/tree/release-0.5.2) by Martin Mitáš (MIT) to locate math in Markdown source. Its MIT notice is included in the distribution. Background rendering uses Qt Concurrent under the same Qt licensing terms described above.

Flowchart layout uses [Dagre 0.8.5](https://github.com/dagrejs/dagre/tree/v0.8.5) and its bundled [Graphlib](https://github.com/dagrejs/graphlib), both copyright 2012–2014 Chris Pettitt, under the MIT license included as Dagre-Graphlib-MIT.txt. The bundle also contains [Lodash](https://github.com/lodash/lodash) modules under the license in licenses/Lodash-MIT.txt.

The bundled Mermaid renderer uses mermaid-rs-renderer 0.3.1 (MIT) and its locked Rust dependencies. Their license texts and copyright notices are included in [Mermaid-renderer-dependencies.txt](licenses/Mermaid-renderer-dependencies.txt). Qt SVG rasterizes the generated diagrams under the Qt terms above. [Renderer source](https://github.com/1jehuang/mermaid-rs-renderer)

Formula rendering dynamically links JKQTMathText and JKQTCommon by Jan W. Krieger, under LGPL-2.1-or-later. The embedded XITS fonts are distributed under the SIL Open Font License 1.1. Their license texts and copyright notices are installed alongside this file. [Corresponding library and font sources](https://github.com/jkriege2/JKQtPlotter/tree/b8cc2909f2498f7bb3ee1830151b3dc71bcf6375). These libraries also use Qt Widgets and Qt XML.
