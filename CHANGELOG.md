# [1.1.0](https://github.com/think-root/bluesky-connector/compare/v1.0.0...v1.1.0) (2026-12-24)


### Features

* show the version in the logs and in the health check ([c883986](https://github.com/think-root/bluesky-connector/commit/c883986e70a2941b4fabe6d8a9321cc83e48fd4e))

# 1.0.0 (2026-12-24)


### Bug Fixes

* **api:** update health check endpoint in docker-compose.yml ([df56202](https://github.com/think-root/bluesky-connector/commit/df5620227b5be823b184d96938e5615303a9cd59))
* **api:** update health check endpoint in Dockerfile ([9908ef3](https://github.com/think-root/bluesky-connector/commit/9908ef375d78a30218bd688a826f72df89204c38))
* **atproto:** do not log recovered failures as errors ([3e0812d](https://github.com/think-root/bluesky-connector/commit/3e0812d82a6520ea6e8fdb5e550d2f40fa45aaf9))
* **atproto:** implement image compression and fix fetch truncation ([a44278d](https://github.com/think-root/bluesky-connector/commit/a44278dfa4ff9995e4f0e3087d36c3079f67f081))
* **docker:** give a running post time to finish on stop ([5ed7201](https://github.com/think-root/bluesky-connector/commit/5ed7201999004dd3671ddd077c29b181464baabc))
* **pkg/atproto:** update MIME type handling in media upload ([63597d8](https://github.com/think-root/bluesky-connector/commit/63597d8efb4c023db96bf08354a299e5b2cb2d64))
* **posts:** count characters, not bytes, when splitting a text ([e40ce5f](https://github.com/think-root/bluesky-connector/commit/e40ce5fc3feac1ec63a5dbaf619f150c8f68a67b))


### Features

* add initial project structure and functionality ([14edfaf](https://github.com/think-root/bluesky-connector/commit/14edfaf12c0dc79164405b767c7518d563cb7d08))
* **atproto:** add hashtag detection and facets to post records ([5164ab9](https://github.com/think-root/bluesky-connector/commit/5164ab941317f2ef6e0e102ba531b5e2ff7d3192))
* **atproto:** add hashtag detection with facet generation for rich text ([a1d92cc](https://github.com/think-root/bluesky-connector/commit/a1d92cc0974043605e049782c2b1524ff3e00b9f))
* **atproto:** add OpenGraph metadata extraction ([8d669f1](https://github.com/think-root/bluesky-connector/commit/8d669f1e9d3e12dd571fa2bbc214ac7446e10f93))
* **client:** append github and opensource hashtags to posts ([cc5bbd4](https://github.com/think-root/bluesky-connector/commit/cc5bbd44fa06c73307a852502ee1e422b48fc81a))
* **client:** implement external URL embeds in posts ([3f277da](https://github.com/think-root/bluesky-connector/commit/3f277dad837c3f0befa1b61afd4be62dd2e852f5))
* **client:** improve URL embedding with OG metadata ([da9ee32](https://github.com/think-root/bluesky-connector/commit/da9ee32d301572ac8fe6c98f76b34384b30281d4))
* **internal/models:** add GetRefString and SetRefString methods for BlobRef ([b73e6ec](https://github.com/think-root/bluesky-connector/commit/b73e6ec4d2c8d0b4cfea571ed7f6848e5e12fa0e))
* **models:** add rich text facets and enhance post record structure ([0d68696](https://github.com/think-root/bluesky-connector/commit/0d68696b222b629856670faefd946f17806da44c))
* **records:** add link detection to post creation ([c3fa332](https://github.com/think-root/bluesky-connector/commit/c3fa3325a3097dd90dc4031736dd16886c600d1a))
* **richtext:** add URL detection function ([f9b688c](https://github.com/think-root/bluesky-connector/commit/f9b688c8fab42258d7b77d6e1702ca11b888a086))
