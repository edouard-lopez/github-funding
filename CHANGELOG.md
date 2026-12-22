# Changelog

## [1.4.0](https://github.com/edouard-lopez/github-funding/compare/v1.3.0...v1.4.0) (2026-12-22)


### Features

* **skill:** install the skill as a Claude Code plugin or with skills.sh ([c9b1633](https://github.com/edouard-lopez/github-funding/commit/c9b1633ad097064d07fa1b978a8d7bbb7ea092909a812aa1ad84c28752e8d0e2))

## [1.3.0](https://github.com/edouard-lopez/github-funding/compare/v1.2.2...v1.3.0) (2026-12-14)


### Features

* **sponsorships:** turn on the Sponsor button of every repository ([e98bfca](https://github.com/edouard-lopez/github-funding/commit/e98bfca249e9580345333830ec2aa56b1489211fd898849b95a4b7a21b9fdbcc))

## [1.2.2](https://github.com/edouard-lopez/github-funding/compare/v1.2.1...v1.2.2) (2026-12-10)


### Bug Fixes

* **validate:** reject a FUNDING.yml that repeats a key ([756ebc8](https://github.com/edouard-lopez/github-funding/commit/756ebc88510285fb75a7c255ebdf86bb383eecc29c0788bbdd96c54b9109217c))

## [1.2.1](https://github.com/edouard-lopez/github-funding/compare/v1.2.0...v1.2.1) (2026-12-07)


### Bug Fixes

* **remove:** reuse the open PR when a re-run finds the file already deleted ([89274e6](https://github.com/edouard-lopez/github-funding/commit/89274e614228ac4fa27a25a2f13d30d007b49ec2198f0671be1fb6b6e372d0fd))

## [1.2.0](https://github.com/edouard-lopez/github-funding/compare/v1.1.0...v1.2.0) (2026-12-07)


### Features

* **cli:** complete commands and flags in bash, zsh and fish ([0077fc1](https://github.com/edouard-lopez/github-funding/commit/0077fc167d0f3b147771f5ddc79c7577c445b0a673a6fef9d548a1b4e3e8dffd))
* **cli:** share --no-color and file-or-URL flags across commands ([4133b8c](https://github.com/edouard-lopez/github-funding/commit/4133b8c80bf4c6a565b216b31941f3534c4c955e9ba02ee5f64e630e59a44019))


### Bug Fixes

* **apply:** title the shared pull request after every file ([b64f0d2](https://github.com/edouard-lopez/github-funding/commit/b64f0d2ae222c04333f1d083fca5b30ccd936046784772206310d43fe309d6b6))


### Performance Improvements

* **scan:** read files in batched GraphQL queries ([92dbccd](https://github.com/edouard-lopez/github-funding/commit/92dbccdb35912f6d15a30493e18e7b63fa625bcfcfa014610ad16e8da6a6df4a))

## [1.1.0](https://github.com/edouard-lopez/github-funding/compare/v1.0.0...v1.1.0) (2026-12-07)


### Features

* **cli:** rename --global to --funding ([9eb95e1](https://github.com/edouard-lopez/github-funding/commit/9eb95e15dfebba7d4485a0fd540c0229dd7aa6bdfcb77f4e6107aefa9c1be6ed))


### Bug Fixes

* print the release version in prebuilt binaries ([d1c4cca](https://github.com/edouard-lopez/github-funding/commit/d1c4ccaf0e8e345c458f3dd85674fe867a82e345de4e341293e8f5ba334d72c2))

## 1.0.0 (2026-12-04)


### Features

* **apply:** publish community health files from a file or URL ([8828385](https://github.com/edouard-lopez/github-funding/commit/8828385aebee22a64c8b5e83d9669eb6782a9caad5f2737f6299082084967617))
* **cli:** COMMAND -h documents every flag of the command ([6f583be](https://github.com/edouard-lopez/github-funding/commit/6f583be1bd817256e0690ae0935e5649eef4f34cf9b9bd571afb34f8255b9ed0))
* **cli:** help on stdout with exit 0, usage errors name the cause, version ([e30b50f](https://github.com/edouard-lopez/github-funding/commit/e30b50fb04773bd354a54c8b3ee0aaa0eff14edf53783cd25e67b51b11d9c73c))
* **funding:** validate and classify FUNDING.yml files ([e793fae](https://github.com/edouard-lopez/github-funding/commit/e793faeac296d54ec2a9509c65403722be6f8ffd12e6047810bd89a8e1f5ca0c))
* **health:** list the default community health files ([fdbd72f](https://github.com/edouard-lopez/github-funding/commit/fdbd72ff2b4de12e7e3dcc381fa9c3773f4ce4379c2ed77b96d1522b99571550))
* **list:** color the diff against the global file ([8105094](https://github.com/edouard-lopez/github-funding/commit/8105094e96749100db5e49ab06e5d83a9beba35ece4b40a9704f040630bd9b37))
* **list:** list FUNDING.yml files of an owner with status icons ([58d8f05](https://github.com/edouard-lopez/github-funding/commit/58d8f057a8a873fbb4468aded356137aa15524a172156fdabc9bcb17ae6cf2de))
* **list:** show a spinner and the time spent ([c95ec42](https://github.com/edouard-lopez/github-funding/commit/c95ec427cecfcc9368229ff14d5b49c04d8d84174b357588cb80ec5a4819ad3c))
* **remove,apply:** highlight repositories in red or green ([83d0043](https://github.com/edouard-lopez/github-funding/commit/83d004391a3b99197c2e7e07eca1295e8c9642358976f60897004fbd7fcf6691))
* **remove,apply:** open ready PRs to remove or publish FUNDING.yml ([b47a7d3](https://github.com/edouard-lopez/github-funding/commit/b47a7d3789c09fa286dbe631310d8e46140c85f1d8583b125ee670e4ca216383))
* **remove,apply:** show a spinner and the time spent ([b60e286](https://github.com/edouard-lopez/github-funding/commit/b60e2868ea836a64b4b1d2179fe309606883fbdb1d0c7febdf325693ade7f300))
* **scan:** read several files of the owner's .github repository ([f8d7e52](https://github.com/edouard-lopez/github-funding/commit/f8d7e52ca10666042f57b13b2d4cce897514fb6360adc28e9c11d1b77a748fd0))
* **skill:** portable github-funding skill with eval cases ([8dc3d7a](https://github.com/edouard-lopez/github-funding/commit/8dc3d7ab587fcc9a50ada2a2cf621e593819feb79c4f30c0539aeb05301fb6f9))
* **template:** ship default FUNDING.yml and drop obsolete lfx_crowdfunding ([b562c58](https://github.com/edouard-lopez/github-funding/commit/b562c58cd8f163c4e99c30554e8c0eeadf3fa6d5d5be0e5065d20dc92f8acbd2))


### Bug Fixes

* **ghcli:** detect 404 from the HTTP status, not the error wording ([a1e34ea](https://github.com/edouard-lopez/github-funding/commit/a1e34eaebe8e001f55c1e492839083bc0851a6ae3844e7ffa5140d24fb00f063))
* **ghcli:** reuse the branch and open PR of an earlier change ([21bcad6](https://github.com/edouard-lopez/github-funding/commit/21bcad6f685bae9e765bc6637f1bf4d1e887480ca3974645706a0ba06389bd76))
* **scan,report:** keep forks identifiable when --forks compares them ([9348a72](https://github.com/edouard-lopez/github-funding/commit/9348a7203f420c88f2b3fbf02166ad420ddc52bee0a304599d8bbcba6b48c16c))
* **scan:** diff from the repository file to the global one ([996c9ed](https://github.com/edouard-lopez/github-funding/commit/996c9ed5c51822596607d80451cecba8e437087a62d06fa66dbc00b79c44db26))


### Performance Improvements

* **scan:** read repositories concurrently, at most 8 at a time ([5873efa](https://github.com/edouard-lopez/github-funding/commit/5873efac1f175cdbf072b9fe3ae8ea98a8e45e5d165d5796541776a103f23625))
