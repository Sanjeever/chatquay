# Third-Party Notices

ChatQuay is licensed under the MIT License. It uses the following third-party packages and assets. This file is informational and must be updated when dependencies change.

## NuGet dependencies

| Package | Version | License |
| --- | --- | --- |
| CommunityToolkit.Mvvm | 8.4.2 | MIT |
| Markdig | 1.6.0 | BSD-2-Clause |
| Microsoft.EntityFrameworkCore.Sqlite | 10.0.15 | MIT |
| Microsoft.EntityFrameworkCore.Design | 10.0.15 | MIT |
| Microsoft.Extensions.Hosting | 10.0.15 | MIT |
| Microsoft.Extensions.Http | 10.0.15 | MIT |
| Microsoft.Extensions.Logging.Abstractions | 10.0.15 | MIT |
| ModelContextProtocol | 1.4.2 | Apache-2.0, copyright ModelContextProtocol contributors |
| Microsoft.Extensions.AI.Abstractions (transitive) | 10.5.2 | MIT |
| Microsoft.WindowsAppSDK | 2.7.0 | Microsoft Software License Terms for the Windows App SDK (included with the package) |
| Microsoft.Windows.SDK.BuildTools | 10.0.28000.3231 | Microsoft Windows SDK license (https://aka.ms/WinSDKLicenseURL) |
| Microsoft.Web.WebView2 (transitive) | 1.0.3719.77 | BSD-3-Clause (Microsoft Corporation) |
| Microsoft.NET.Test.Sdk | 17.14.2 | MIT |
| xunit | 2.9.3 | Apache-2.0 |
| xunit.runner.visualstudio | 2.8.2 | Apache-2.0 |

Test-only packages are not part of the distributed application.

## Vendored assets

| Asset | Version | License |
| --- | --- | --- |
| highlight.min.js | 11.12.0 | BSD-3-Clause, copyright Josh Goebel and other highlight.js contributors |
| highlight-github.min.css, highlight-github-dark.min.css | 11.12.0 | BSD-3-Clause, part of highlight.js |
| katex.min.js, katex.min.css, katex-auto-render.min.js, fonts/ | 0.16.11 | MIT, copyright KaTeX contributors |
| mermaid.min.js | 11.4.1 | MIT, copyright Knut Sveidqvist and contributors |

The KaTeX and Mermaid license texts are stored next to the assets as `LICENSE-katex.txt` and `LICENSE-mermaid.txt`.

These files are stored under `src/ChatQuay.App/Assets/Web` and are loaded from local disk at runtime. No CDN is used.

## WebView2 SDK license

```text
Copyright (C) Microsoft Corporation. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * The name of Microsoft Corporation, or the names of its contributors
may not be used to endorse or promote products derived from this
software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## highlight.js license

```text
BSD 3-Clause License

Copyright (c) 2006, Ivan Sagalaev.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice,
  this list of conditions and the following disclaimer in the documentation
  and/or other materials provided with the distribution.

* Neither the name of the copyright holder nor the names of its
  contributors may be used to endorse or promote products derived from
  this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## Microsoft platform components

The application references and redistributes Microsoft Windows App SDK, Windows SDK build tools and WebView2 components under their respective Microsoft license terms. Those terms are shipped with the NuGet packages and are not replaced by this file.

## License compatibility

All direct dependencies use MIT, BSD, Apache-2.0 or Microsoft platform licenses compatible with distributing ChatQuay under MIT. No GPL or AGPL dependency is included.
