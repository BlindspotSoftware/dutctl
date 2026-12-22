# Changelog

## [1.0.0-beta.3](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-beta.2...v1.0.0-beta.3) (2026-12-22)


### ⚠ BREAKING CHANGES

* FileTransferRequest, FileChunk and FileTransferResponse replace the File and FileRequest messages on the Run stream, so dutagent and dutctl must be upgraded together. In module.Session, RequestFile takes a context and writes the file to a writer, and SendFile takes a context and an optional size and returns once the client has the file.

### Features

* add a gpio-sensor module ([2598a87](https://github.com/BlindspotSoftware/dutctl/commit/2598a87bf7fe31db7d5b7d87a1317a8c5e528e36))
* files transfer in 1 MiB chunks ([347902f](https://github.com/BlindspotSoftware/dutctl/commit/347902f3737ec544c43f69c8708e6308ffdb4c22))


### Bug Fixes

* gpio modules no longer expose their backend's methods ([c0f7aa8](https://github.com/BlindspotSoftware/dutctl/commit/c0f7aa8b95de8ecf7b79fd9ccbe272fc943b5e3b))
* serial ports work after a worker reboots ([2e6d007](https://github.com/BlindspotSoftware/dutctl/commit/2e6d007872a9e1380cec3d76dea2fecec370654c))


### Documentation

* record why files transfer in chunks ([d61dea9](https://github.com/BlindspotSoftware/dutctl/commit/d61dea98e02af1feca95f5f3900d5f5ec30aaf75))


### Other Work

* bump charm.land/bubbles/v2 from 2.2.1 to 2.2.2 ([cf7d863](https://github.com/BlindspotSoftware/dutctl/commit/cf7d863afd92c28ff0212599e0b55850aa2a73b5))
* bump charm.land/bubbletea/v2 from 2.1.1 to 2.1.2 ([3342aa8](https://github.com/BlindspotSoftware/dutctl/commit/3342aa899aba1377048e55ed557f2e07345a7b42))
* bump charm.land/bubbletea/v2 from 2.1.2 to 2.2.0 ([7027cbc](https://github.com/BlindspotSoftware/dutctl/commit/7027cbcc178cede01838dbdc7e2ac1ac1e9f2bd6))
* bump charm.land/bubbletea/v2 from 2.2.0 to 2.4.1 ([a65053c](https://github.com/BlindspotSoftware/dutctl/commit/a65053c049dd08a3c922051813df9dbaf6f93550))
* bump charm.land/lipgloss/v2 from 2.0.6 to 2.1.0 ([fe82d1e](https://github.com/BlindspotSoftware/dutctl/commit/fe82d1e067950274aa2281136e05e86c3fe33eec))
* bump github.com/charmbracelet/x/ansi from 0.11.9 to 0.11.10 ([a6f0512](https://github.com/BlindspotSoftware/dutctl/commit/a6f05121fc6a5cae659b67b0dbad6394f86bbe0f))
* bump github.com/charmbracelet/x/vt from 0.1.0 to 0.1.2 ([306a0dc](https://github.com/BlindspotSoftware/dutctl/commit/306a0dc3dfb04bf95250998f0fe33234fd8f7dc7))
* bump golang.org/x/crypto from 0.58.0 to 0.59.0 ([b71534d](https://github.com/BlindspotSoftware/dutctl/commit/b71534d2ca1114305e9ba37ff77fe65e6a34aaee))
* bump golang.org/x/crypto from 0.59.0 to 0.60.0 ([e86f8b9](https://github.com/BlindspotSoftware/dutctl/commit/e86f8b99ff5a38fb42d83db55282cb0bfd34920c))
* bump golang.org/x/crypto from 0.60.0 to 0.62.0 ([c567348](https://github.com/BlindspotSoftware/dutctl/commit/c56734813044435c254e2de47caafc57041279de))
* bump golang.org/x/mod from 0.43.0 to 0.44.0 ([2f80cfc](https://github.com/BlindspotSoftware/dutctl/commit/2f80cfc75e68b7bc2c3ae4302c1532a25509c543))
* bump golang.org/x/sys from 0.50.0 to 0.51.0 ([2d14451](https://github.com/BlindspotSoftware/dutctl/commit/2d144514eff1cff58d19c2197b28e89e533e596d))
* bump golang.org/x/term from 0.48.0 to 0.49.0 ([f6e0bd1](https://github.com/BlindspotSoftware/dutctl/commit/f6e0bd1e0351822c4de06927af34e53d18755755))
* decide the gpio active level in one place ([ecf8ca4](https://github.com/BlindspotSoftware/dutctl/commit/ecf8ca4b3390aa9d03adc5a2e9fe99b4c3cd3bc6))
* drop the Flag suffix from the version flag variable ([360662b](https://github.com/BlindspotSoftware/dutctl/commit/360662b9ea06dc9a5f3fac5759369f596ed6bfe5))
* give dutserver's Run nolint directive a reason ([8194a15](https://github.com/BlindspotSoftware/dutctl/commit/8194a152dd92cfa3b8533d39f56c4291b3212053))
* give every nolint directive a reason and one spelling ([55c7fe0](https://github.com/BlindspotSoftware/dutctl/commit/55c7fe0d7fce463966c3b1aef4044a3f7931d976))
* give the gpio package one file per module ([893a429](https://github.com/BlindspotSoftware/dutctl/commit/893a42990ea35c8c10f0e25e6a3570a13314e712))
* name the numbers mnd flagged in the config parser and flash ([f67c10d](https://github.com/BlindspotSoftware/dutctl/commit/f67c10debff9a3b6ffcc765b09246151b9589e13))
* read the run response's message through its getter ([b40790d](https://github.com/BlindspotSoftware/dutctl/commit/b40790d06d2a327d569fa53c0830b7d68547a649))
* remove nolint directives from test files ([7d65438](https://github.com/BlindspotSoftware/dutctl/commit/7d65438f46f395fe8f088f0e5ddd92f316e3a973))

## [1.0.0-beta.2](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-beta.1...v1.0.0-beta.2) (2026-11-16)


### ⚠ BREAKING CHANGES

* the modules dummy-status, dummy-console and dummy-ft are gone, and a configuration that uses them no longer loads. Use wrap-print, wrap-raw, wrap-upload and wrap-download instead. The example configuration moved from contrib/ into the demo package.

### Features

* add NETIO PDU backend ([c571f8f](https://github.com/BlindspotSoftware/dutctl/commit/c571f8f4050da902c05dcaf53230002bba17ce0f))
* open a TUI when dutctl runs on a terminal ([48ca9d3](https://github.com/BlindspotSoftware/dutctl/commit/48ca9d3a5d059a1c61485643734bdc1daffacf19))
* reconnect temporarily disconnected serial devices ([9e59842](https://github.com/BlindspotSoftware/dutctl/commit/9e59842a175f5acbde73da8381aac3644bb034ea))
* replace the dummy modules with wrap modules and a simulated board ([4950152](https://github.com/BlindspotSoftware/dutctl/commit/4950152b63d6d69c8433833f4f378a26ad0c3ba9))
* say on start that the TUI is experimental ([4d97f9b](https://github.com/BlindspotSoftware/dutctl/commit/4d97f9bd21b4a46b4e6680ba2b2e764b182428c0))


### Bug Fixes

* close the flash image file after every transfer ([eb6cd0a](https://github.com/BlindspotSoftware/dutctl/commit/eb6cd0ab9f8f72be1be1b4def51939dcd1aa8a2a))
* end a cancelled ssh command during the handshake ([0dd8bf8](https://github.com/BlindspotSoftware/dutctl/commit/0dd8bf84fe7cbeb9bc516d46e74cb808ca30e0f2))
* fail an ipmi or wifisocket command the module does not know ([90617a0](https://github.com/BlindspotSoftware/dutctl/commit/90617a0f22e0f9516e73dcb1646bfbf6d08d5c57))
* fail an upload of the file module whose file does not close ([20614e8](https://github.com/BlindspotSoftware/dutctl/commit/20614e87bb9ce704af03dec5887cef2c87b8d35e))
* forward a quiet shell command's stderr ([4caf5cf](https://github.com/BlindspotSoftware/dutctl/commit/4caf5cf8ce772a6f0aa50f3ce06d5b00e1288dca))
* give every flash run an image file of its own ([c0337b6](https://github.com/BlindspotSoftware/dutctl/commit/c0337b6bf676e601a011719fd76160b0a74cf3dd))
* keep every oneline record on one line ([3a0e871](https://github.com/BlindspotSoftware/dutctl/commit/3a0e8711b110b0cb01b90bfd81572ecbfcbcb34e))
* leave an active-low gpio button released when the agent stops ([7f1e54d](https://github.com/BlindspotSoftware/dutctl/commit/7f1e54d87b48117e97353a9e49269d3636de3760))
* log the address the RPC service bound, once it is bound ([0a8c019](https://github.com/BlindspotSoftware/dutctl/commit/0a8c01935c72da48486c98094bf3ca8ea6b2a0c1))
* remove the file the dummy file transfer module saves ([6f9c63a](https://github.com/BlindspotSoftware/dutctl/commit/6f9c63a044a621c71e8d20a367937bc8b16d26ca))
* remove the image of a flash-emulate run when the run ends ([11b6f42](https://github.com/BlindspotSoftware/dutctl/commit/11b6f42fb19c869427830f45372e3ac581e19fe7))
* say that the agent cannot be reached when a run cannot start ([a95b24a](https://github.com/BlindspotSoftware/dutctl/commit/a95b24a64c492306130fa8a142cd808680b2a9f1))
* show the configured duration in the help of time-wait ([fc2ed2e](https://github.com/BlindspotSoftware/dutctl/commit/fc2ed2e82ca5137b90542f8362579881869b9827))


### Documentation

* ask modules to keep the files of a run in a directory of its own ([fb30713](https://github.com/BlindspotSoftware/dutctl/commit/fb30713a96079d1cd58aa00bd7ea3924a3344d42))
* follow the moved example configuration and workflows in the decision records ([f8876c4](https://github.com/BlindspotSoftware/dutctl/commit/f8876c4704961803fe0accaebc6c12c559d15c25))
* link the later decisions that the decision records lacked ([9e45803](https://github.com/BlindspotSoftware/dutctl/commit/9e4580372ef8c36bfd474ebcfee3d6804dd34bb9))
* record the decision to keep the files of a run in a directory of its own ([d6bb2d9](https://github.com/BlindspotSoftware/dutctl/commit/d6bb2d955396ab4b099fa1107e8ada699b09b55c))
* record the decision to pre-review pull requests with Copilot ([af53c0a](https://github.com/BlindspotSoftware/dutctl/commit/af53c0a9595c80cd0de103d95f7d48d98f7567b5))
* record the TUI on a terminal ([adc186b](https://github.com/BlindspotSoftware/dutctl/commit/adc186b669d46e260cd756a4c302e5aec085ebcf))
* say what a module's Init checks and what it leaves alone ([14cae86](https://github.com/BlindspotSoftware/dutctl/commit/14cae865fa7ed20810f3915f98b7c4a006200f35))
* say what becomes of input the user sends before a console opens ([d3c54a5](https://github.com/BlindspotSoftware/dutctl/commit/d3c54a55b7dfabaceeaec4850dc71631509df414))
* update the logging guide for the module lifecycle and errors ([b547bee](https://github.com/BlindspotSoftware/dutctl/commit/b547beeb80aef99bad126a692aa10ad8fd38ecce))


### Other Work

* build dutctl and dutagent with the Taskfile again ([b0065e6](https://github.com/BlindspotSoftware/dutctl/commit/b0065e698ae5ee7e0fc559b3a1b12a642787c74b))
* bump golang.org/x/mod from 0.42.0 to 0.43.0 ([7f5d123](https://github.com/BlindspotSoftware/dutctl/commit/7f5d123035301ca65a0bf3edd41d20336ae94ae6))
* bump golang.org/x/term from 0.47.0 to 0.48.0 ([8a55e7a](https://github.com/BlindspotSoftware/dutctl/commit/8a55e7a4d59dbfbc6df64e4e81597dd596367491))
* check every agent configuration of the repository in the unit tests ([12bf522](https://github.com/BlindspotSoftware/dutctl/commit/12bf522292d4e80c353557b21f38437883fdb032))
* check the session, the configuration and the modules end to end ([299baae](https://github.com/BlindspotSoftware/dutctl/commit/299baae2586a9647343508e64cc0bcd22a91e0bb))
* create the temporary directory the example unit points TMPDIR at ([536ab82](https://github.com/BlindspotSoftware/dutctl/commit/536ab826f26e02e77b65f70e9dc804947b8c1f68))
* keep the paths of a file transfer in the run's locals ([74fae00](https://github.com/BlindspotSoftware/dutctl/commit/74fae003b20348c2a6ce5eba2d6814c072ef47cc))
* let one client process run commands one after another ([56fe1f6](https://github.com/BlindspotSoftware/dutctl/commit/56fe1f678cef0fd66e725f8b8995093c98a8f49a))
* let the client's unary calls return their data ([0df0f1a](https://github.com/BlindspotSoftware/dutctl/commit/0df0f1a0c26c360c54c914304fd173c943488737))
* let the team review the files that steer Copilot's review ([bf90678](https://github.com/BlindspotSoftware/dutctl/commit/bf90678cc3531af94a157f3437332651adeab597))
* run dutctl against a local dutagent ([78ee6f9](https://github.com/BlindspotSoftware/dutctl/commit/78ee6f96aa364887c30dc59e0e8901ebfcb2c0d7))
* share the pseudo-terminal helpers between test packages ([539fb47](https://github.com/BlindspotSoftware/dutctl/commit/539fb47b6fc09dd9bf785aba1ed5a2d14b8ef4c1))
* wrap the errors of the dummy file transfer module ([2dfa269](https://github.com/BlindspotSoftware/dutctl/commit/2dfa26907187a89956d8e3e4ce925528ae77aaad))

## [1.0.0-beta.1](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-alpha.5...v1.0.0-beta.1) (2026-11-05)


### ⚠ BREAKING CHANGES

* the module dummy-repeat no longer exists; a dutagent configuration that names it fails to load. Use dummy-console instead; its "line" demo matches the old behaviour.
* dutctl no longer forwards its standard input to a module that has not opened a console, Ctrl-C does not end a raw console session (Ctrl-A x does), and the stream protocol changed with the preceding commits; dutctl and dutagent must be updated together.
* module.Session loses Console and gains OpenConsole, with the new types ConsoleOptions, ConsoleMode and Console; every module that used Console must open its console with a mode. The fields of mock.Session that back a console change accordingly.
* the Console message is replaced by ConsoleInput and ConsoleOutput, and RunRequest and RunResponse gain the console events. dutctl and dutagent must be updated together; mixed versions across this change are not supported.
* the wire path of the Register call changes, so an agent and a dutserver from before and after this change cannot register with each other. Update both together.
* dutagent -a, dutctl -s and dutserver -s default to port 2024 instead of 1024. To keep the old port, give it explicitly, e.g. dutctl -s localhost:1024.

### Features

* add an interactive mode to the serial module ([a31d088](https://github.com/BlindspotSoftware/dutctl/commit/a31d0887697e43073414951e3ca20afae0172a31))
* change the default port to 2024 ([2b15e6e](https://github.com/BlindspotSoftware/dutctl/commit/2b15e6ebd2a2466285fedaf69768abbf13d17de1))
* drive consoles from the client in line or raw mode ([4ce8e34](https://github.com/BlindspotSoftware/dutctl/commit/4ce8e34910031b3e34566f30beddd777a76d9ea7))
* frame consoles on the run stream ([e8b263f](https://github.com/BlindspotSoftware/dutctl/commit/e8b263fe764efb087747f9bfd6ea312b0990f779))
* give an address without a port the default port 2024 ([80c38ff](https://github.com/BlindspotSoftware/dutctl/commit/80c38ff16dc6a4a392d83a3cd196c833dfe9ba26))
* gpio messages name the switch or button ([74b96bf](https://github.com/BlindspotSoftware/dutctl/commit/74b96bf8efd42512239463372d250cd79e15ca83))
* let a user run different commands on a device at once ([2e8f6d3](https://github.com/BlindspotSoftware/dutctl/commit/2e8f6d3ef1f81c1c0945e23363b6c75692635628))
* let modules open a console in line or raw mode ([095eb54](https://github.com/BlindspotSoftware/dutctl/commit/095eb54316ce3d2316eea2e3221e1458e4ccd62d))
* map the line endings of what a serial device sends ([273d93f](https://github.com/BlindspotSoftware/dutctl/commit/273d93ffcf2d1bea0ea327bc0351450249241b40))
* replace the dummy-repeat module by dummy-console ([9bfbf5b](https://github.com/BlindspotSoftware/dutctl/commit/9bfbf5b8cc08195cc72aa32e1ce282294febaf24))


### Bug Fixes

* hand a console the tail of a message without waiting for the next ([6e95e3f](https://github.com/BlindspotSoftware/dutctl/commit/6e95e3f7cdf8276244ef0896e7e7b02b8403d7c9))
* keep a file the client uploads from being taken by the downstream worker ([5c31665](https://github.com/BlindspotSoftware/dutctl/commit/5c31665a3bdfa3e4607f6debad32d01cea1c49df))
* log a refused run as a warning, not an error ([87460da](https://github.com/BlindspotSoftware/dutctl/commit/87460dac6e2e3219f3281d3cd757c37865758af2))
* parse the escape sequences in the serial output as a terminal does ([30944d4](https://github.com/BlindspotSoftware/dutctl/commit/30944d445b0ee53cf5a6b2c3ade8d92dd1531bd3))
* say a device running another user's command is in use ([13bcfa9](https://github.com/BlindspotSoftware/dutctl/commit/13bcfa983393d295d3c6b068e56c6a135b50abea))
* serialise memory-mapped GPIO access ([fce8f09](https://github.com/BlindspotSoftware/dutctl/commit/fce8f09dba831d8ac0b9474d241aec60fb5cb0be))


### Documentation

* add an AI usage policy ([ddfbcb8](https://github.com/BlindspotSoftware/dutctl/commit/ddfbcb8a93e08dfe6d2e65013a4c3c124716e7ff))
* align the commit message guide with commitlint and release-please ([93d3ee6](https://github.com/BlindspotSoftware/dutctl/commit/93d3ee6ee6fd4a0df24f057fb308f7c687568b3d))
* align the configuration reference with the parser ([a049418](https://github.com/BlindspotSoftware/dutctl/commit/a049418c4452cb04677e9114de4cff6b7db125a2))
* fix the module registration example ([7fccec4](https://github.com/BlindspotSoftware/dutctl/commit/7fccec4b8fda7be364512c74234f2a6c18c70d8d))
* link the decision records from the system overview ([02def91](https://github.com/BlindspotSoftware/dutctl/commit/02def91e9fea7c046fa9488be2b86f00d359ce6f))
* list the module API as a primary public interface ([ff67ade](https://github.com/BlindspotSoftware/dutctl/commit/ff67adeb784e987efa83307394598a266c1dc048))
* make the command argument examples work ([c44813d](https://github.com/BlindspotSoftware/dutctl/commit/c44813d830ce43cad8d3622e40182d94f77cf7c9))
* record architecture decisions in docs/decisions ([218e60d](https://github.com/BlindspotSoftware/dutctl/commit/218e60d92ca34ac6531fc39ac36fc5e8c36f41bc))
* record the decision to frame consoles in line or raw mode ([82c434c](https://github.com/BlindspotSoftware/dutctl/commit/82c434cb1d8cbfdb9cc5c8e9f72462c47e852ce3))
* record the decision to run a user's different commands side by side ([e188816](https://github.com/BlindspotSoftware/dutctl/commit/e188816815360d86e27bcdecba413e6d53484d1c))
* record the module API as a primary public interface ([ddeb20a](https://github.com/BlindspotSoftware/dutctl/commit/ddeb20a5a821f2fcf49dd5f520e3a4d3179b0a8d))
* record why the relay protocol is versioned as alpha ([0d42f91](https://github.com/BlindspotSoftware/dutctl/commit/0d42f919006c89eee45a2d61f27996414ae417b5))
* say in the protocol which lock a forced unlock releases ([b1b1444](https://github.com/BlindspotSoftware/dutctl/commit/b1b1444e3137514d571666831d900b2f4987886b))
* say when documentation gets a commit of its own ([7f70029](https://github.com/BlindspotSoftware/dutctl/commit/7f700290f8556f2915c53e6c21477792e68e42a5))
* stop calling device locks advisory ([e184f85](https://github.com/BlindspotSoftware/dutctl/commit/e184f85a8a1be7c372d07a57a9af8b8969e8cec6))


### Other Work

* bump connectrpc.com/connect from 1.21.0 to 1.21.1 ([7196d20](https://github.com/BlindspotSoftware/dutctl/commit/7196d20dc6856b2320f35a5a7515fbfa1dadf5a2))
* bump github.com/go-playground/validator/v10 ([f29bd03](https://github.com/BlindspotSoftware/dutctl/commit/f29bd03cabdfe49dc989e216b89601101f105eaf))
* bump golang.org/x/crypto from 0.57.0 to 0.58.0 ([10a528c](https://github.com/BlindspotSoftware/dutctl/commit/10a528cab30b8c83ba5e1a8595fec3068cf13ca4))
* bump golang.org/x/mod from 0.41.0 to 0.42.0 ([d44805b](https://github.com/BlindspotSoftware/dutctl/commit/d44805b4a963ecc6f22bb08b9bdea2149e004eb4))
* correct the port comment in the example systemd unit ([3f6897c](https://github.com/BlindspotSoftware/dutctl/commit/3f6897c6897e4908138a096d9f37c3f29170d001))
* cover the interactive serial console in the firmware CI ([9e4c028](https://github.com/BlindspotSoftware/dutctl/commit/9e4c0289b3dcdd50a3afe4d69cc3218e4d50bbae))
* fix the serial baud key in the test config ([5161ff1](https://github.com/BlindspotSoftware/dutctl/commit/5161ff1fde6115cee2ccad6bd3d4fdd07022d3b6))
* hand each run a lease that only it releases ([a07d9b8](https://github.com/BlindspotSoftware/dutctl/commit/a07d9b8b3f6ed68116ff745128ea4ed96d3930c5))
* move the relay service into its own alpha package ([18d15ba](https://github.com/BlindspotSoftware/dutctl/commit/18d15ba5dfe2e53b811a82665d7063f634606a46))
* number the 1.0.0 pre-releases as betas ([818eb1c](https://github.com/BlindspotSoftware/dutctl/commit/818eb1cfcf1875b98c9b7de43c1c419e3d2ff6b3))
* process the serial port's bytes in one place for every mode ([ab8301e](https://github.com/BlindspotSoftware/dutctl/commit/ab8301e9ea4dc5ece395d6a31d877fe1bdaad695))
* run a command beside an open console in the firmware CI ([5e8ceea](https://github.com/BlindspotSoftware/dutctl/commit/5e8ceeabc158b9928e46ef4054b883a5df41262e))

## [1.0.0-alpha.5](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-alpha.4...v1.0.0-alpha.5) (2026-10-04)


### Features

* let the locker take no new work while the agent stops ([b62160a](https://github.com/BlindspotSoftware/dutctl/commit/b62160a7d437e35a818db9c0e970ffe5a670718e))
* stop the agent in stages on stop signals ([52a6e1b](https://github.com/BlindspotSoftware/dutctl/commit/52a6e1ba2acf30dd5283e2ac8350016ee393a4d2))
* warn while a cancelled module keeps its device busy ([f8eac19](https://github.com/BlindspotSoftware/dutctl/commit/f8eac19fd0295e2dc32496b438eed856f7220a4f))


### Bug Fixes

* bound module deinitialization even when a module ignores its context ([1a1a588](https://github.com/BlindspotSoftware/dutctl/commit/1a1a588e0f46c5888cc58ed2ab194962502909d4))
* keep the device busy until its modules have returned ([597af6f](https://github.com/BlindspotSoftware/dutctl/commit/597af6f6f90495bec0cc0131bd8a5148e0753c60))
* let a forced unlock release only a reservation ([4a8e3d9](https://github.com/BlindspotSoftware/dutctl/commit/4a8e3d96549d62e80a752efc0256f58810a04a15))
* log a module stopped by a cancellation as a warning ([a070e62](https://github.com/BlindspotSoftware/dutctl/commit/a070e62ae945eb9716cdc392874ce87479967a23))
* run one command at a time on a device, even for its owner ([bebf27f](https://github.com/BlindspotSoftware/dutctl/commit/bebf27f7a746b5cee91100dc66a0f766a378bd02))


### Documentation

* describe how commands and the agent end ([0c8ac5b](https://github.com/BlindspotSoftware/dutctl/commit/0c8ac5b913f8285599a9803d2118319e414937ca))


### Other Work

* drive the Run handler end to end through a stream seam ([9236fa8](https://github.com/BlindspotSoftware/dutctl/commit/9236fa8c51a960e6bc705b33645571a02e6120e7))
* let the example systemd unit leave the stop to dutagent ([11c674e](https://github.com/BlindspotSoftware/dutctl/commit/11c674e79f01aa8c33c0bfe63531415a6cf78783))
* remove the unused fsm package and stream fake ([6e7b2e4](https://github.com/BlindspotSoftware/dutctl/commit/6e7b2e4a60470d60cc268643c7d4bcdac563dd93))
* run the Run RPC as straight-line code ([216e818](https://github.com/BlindspotSoftware/dutctl/commit/216e8182defed8728aa6e560520ee63ab0328c55))

## [1.0.0-alpha.4](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-alpha.3...v1.0.0-alpha.4) (2026-09-29)


### Bug Fixes

* add missing newline to flash and flash-emulate status output ([2952bf2](https://github.com/BlindspotSoftware/dutctl/commit/2952bf2204b456c06c6c23b6cf352c41bffb616c))
* add missing newline to gpio-switch on/off/toggle output ([c31818e](https://github.com/BlindspotSoftware/dutctl/commit/c31818e95963accc96440e40d13b7c7285332135))
* exit non-zero when -check-config or -dry-run fails ([d005565](https://github.com/BlindspotSoftware/dutctl/commit/d005565147e5f29445dbe8ec1d41e1bc6cb44331))
* wait for the broker workers before the Run handler returns ([84c0fe2](https://github.com/BlindspotSoftware/dutctl/commit/84c0fe25c24d80b936fed791503b8c91e927221d))


### Other Work

* bump connectrpc.com/connect from 1.20.0 to 1.21.0 ([aebb60a](https://github.com/BlindspotSoftware/dutctl/commit/aebb60a756aea3f56c2052999fdd37ff19915268))
* bump github.com/go-playground/validator/v10 ([1dbc32f](https://github.com/BlindspotSoftware/dutctl/commit/1dbc32f8e863394955558f1c75c5bf4f90673e4f))
* bump golang.org/x/crypto from 0.55.0 to 0.56.0 ([6a3856d](https://github.com/BlindspotSoftware/dutctl/commit/6a3856d9cf25d4f4ef9f9b69019bf37060563954))
* bump golang.org/x/crypto from 0.56.0 to 0.57.0 ([d6238df](https://github.com/BlindspotSoftware/dutctl/commit/d6238df098b8218542414e23b7ae12bfedb31b0d))
* resolve golangci-lint v2.14.0 findings ([9a3e7e5](https://github.com/BlindspotSoftware/dutctl/commit/9a3e7e5759bc72de26b0b2cdac47b76b61fa6b3d))

## [1.0.0-alpha.3](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-alpha.2...v1.0.0-alpha.3) (2026-09-09)


### Bug Fixes

* agent can open serial ports and programmers ([40c9b94](https://github.com/BlindspotSoftware/dutctl/commit/40c9b945a7ce7bbd8f34c6a444c4d4269850f0bd))
* broken permissions on /dev/mem and /dev/gpiomem ([2f3f119](https://github.com/BlindspotSoftware/dutctl/commit/2f3f1193683f28ae022078d633560417e5bea2bb))
* logging level info by default ([b95f11c](https://github.com/BlindspotSoftware/dutctl/commit/b95f11c84954350cf9ce6dcbdd5c2c5937aafd58))
* streams no longer die 10s after connecting ([eef3554](https://github.com/BlindspotSoftware/dutctl/commit/eef35542dc3fa4ded6b149af8bd07f9f583f015a))


### Other Work

* bump arduino/setup-task from 2 to 3 ([e611278](https://github.com/BlindspotSoftware/dutctl/commit/e61127801930930211d5ce9c2d58d80d3dc926c3))
* bump github.com/go-playground/validator/v10 ([acbb0b3](https://github.com/BlindspotSoftware/dutctl/commit/acbb0b3e74261627fa44a5ff52bf7bcc16733eff))
* cover every dutctl module in firmware CI ([0645253](https://github.com/BlindspotSoftware/dutctl/commit/06452538fc5b1796066b5dd202df54e62485ec16))
* pdu test waits 1s between outlet commands ([ebac3f0](https://github.com/BlindspotSoftware/dutctl/commit/ebac3f0c4a616e4579d7b71c6e740e9cd6d07f27))

## [1.0.0-alpha.2](https://github.com/BlindspotSoftware/dutctl/compare/v1.0.0-alpha.1...v1.0.0-alpha.2) (2026-08-24)


### ⚠ BREAKING CHANGES

* LockResponse now carries its lock fields under a nested LockState message, and DetailsRequest.cmd is renamed to command.
* the -force flag is removed; use "dutctl <device> unlock force" to break a lock held by another user.
* the version header is renamed from X-Dutctl-Version to Dutctl-Version and moved from internal/rpc to the new public pkg/headers. External clients must send and read the new name.
* The serial module's invocation changed. It no longer accepts a single optional expect regex; callers must pass an explicit step sequence. For example, `serial "(?i)hello"` becomes `serial -- expect "(?i)hello"`. Existing configs/scripts using the old form must be updated.
* The `main` YAML config key on modules is replaced by `passthrough`. Existing config files must be updated.
* The dutagent configuration changed. Existing configurations must be updated in the following way: From commands:   - name: example     modules:       - name: flash         options:           file: firmware.bin To commands:   - name: example     uses:       - name: flash         with:           file: firmware.bin
* Flash module removed default tool. Users must now explicitly configure the tool option in their flash module configuration.
* The -v flag now enabled verbose output, while version information is printed with the 'dutctl version' command.
* The client does not add an extra newline to received Print messages anymore.

### Features

* add --log level and keep diagnostics off stdout ([93df26a](https://github.com/BlindspotSoftware/dutctl/commit/93df26a26b53880c5ddc4c00586825e301e05d7a))
* add command-level argument templating ([711c8d2](https://github.com/BlindspotSoftware/dutctl/commit/711c8d29f3986a46283a8d21bfafd38fc28caffa))
* add dpcmd support ([13a4ace](https://github.com/BlindspotSoftware/dutctl/commit/13a4acee09848ff7458bb4eb7bf7dfbdbbd07109))
* add emulate module for em100 support ([268bb80](https://github.com/BlindspotSoftware/dutctl/commit/268bb80c75e0c8d398d0e6270e14165b8b4cbd86))
* add file module for bidirectional file transfers ([ded8a2c](https://github.com/BlindspotSoftware/dutctl/commit/ded8a2cf7bc96061d743df511bb3060c47a087f6))
* add flashprog support to flash module ([7a9c309](https://github.com/BlindspotSoftware/dutctl/commit/7a9c30990ebce4ad84b3dbddbf5677c01e9823ad))
* add further output options to dutctl ([5c027cc](https://github.com/BlindspotSoftware/dutctl/commit/5c027ccb170f37eb35a64ac16596872674ba936d))
* add Gude PDU support via pluggable vendor backends ([15fdd24](https://github.com/BlindspotSoftware/dutctl/commit/15fdd24d7367b174209272f3df5fae6fa8ef6f4b))
* add lock and unlock client commands ([f2b5ea8](https://github.com/BlindspotSoftware/dutctl/commit/f2b5ea834299c5716a90662549fcef64408df0f9))
* add Lock and Unlock RPCs with agent handlers ([99ccc6b](https://github.com/BlindspotSoftware/dutctl/commit/99ccc6b2b3097d0cb57f8bdd6d0d078daaf0ba88))
* add per-device Locker engine ([c825745](https://github.com/BlindspotSoftware/dutctl/commit/c82574542146506ab90767df3befcbd52b61a91c))
* add structured logging to dutagent and dutserver ([311b765](https://github.com/BlindspotSoftware/dutctl/commit/311b765c93a074cd5acd3ddef85bb70d8cacac6c))
* add systemd service ([377e47e](https://github.com/BlindspotSoftware/dutctl/commit/377e47e6dc57b46454279ee80155ef2c761a4af9))
* add wifi socket module ([329161d](https://github.com/BlindspotSoftware/dutctl/commit/329161d5b3834edc5b871741e5feea059a350b48))
* agent and client verify dutctl versions ([20e5d70](https://github.com/BlindspotSoftware/dutctl/commit/20e5d70907efda22554bb00696a5ad331fd05b75))
* annotate YAML config errors with device, command, and line ([71a0968](https://github.com/BlindspotSoftware/dutctl/commit/71a0968fa6aeaef1ee938f01930a62b41a5c9e4a))
* apply an agent default lock duration and nudge cooperative use ([0749886](https://github.com/BlindspotSoftware/dutctl/commit/0749886dd892f4ec35cc467c3ebec805e66d741e))
* bound client RPCs with a signal-aware per-call deadline ([f760ca3](https://github.com/BlindspotSoftware/dutctl/commit/f760ca36738bcf2e5ee3ab3f506f6e013c2eb0f6))
* consolidate reserved keywords into internal/keyword ([c614f79](https://github.com/BlindspotSoftware/dutctl/commit/c614f79a6b4fac30da8dfcf45308d1be0818e338))
* default to list when dutctl is run without arguments ([352a464](https://github.com/BlindspotSoftware/dutctl/commit/352a46488462dbf0ecb84ca5c90ea2beef496a3a))
* drain in-flight RPCs on signal instead of cutting them ([3a22eb5](https://github.com/BlindspotSoftware/dutctl/commit/3a22eb5d4fd26b4a2fa71756a69838b1edbb2a7d))
* dutctl verbose output flag ([abb8d67](https://github.com/BlindspotSoftware/dutctl/commit/abb8d67afcfc56a7d713a9c64e2329503d5340f4))
* embed release version constant ([f21b45d](https://github.com/BlindspotSoftware/dutctl/commit/f21b45de4fb9e6db83fbd3dc9b9356cdec1c2ce1))
* enforce per-device locking on Run ([9c33e80](https://github.com/BlindspotSoftware/dutctl/commit/9c33e80aba784eb83c106589c898ca942b33dd50))
* establish reusable test doubles ([62a5c99](https://github.com/BlindspotSoftware/dutctl/commit/62a5c990e7b69f73aa1126b5dfb89b406a51b66a))
* extend module.Session interface  with fmt-style print functions ([3432675](https://github.com/BlindspotSoftware/dutctl/commit/34326753a2a6afc4722329d5e87a8ca6caa89ba4))
* honor context cancellation in modules, startup, and relay ([56c1774](https://github.com/BlindspotSoftware/dutctl/commit/56c17742823c444e3eef7cadf196f32ee0a6b6b8))
* log lock expiry and auto-lock lifecycle at the locker ([1740942](https://github.com/BlindspotSoftware/dutctl/commit/1740942f5d168c0d1b9ad3d91a6b2c40ef6423ad))
* reject reserved command names in device config ([81ee7f6](https://github.com/BlindspotSoftware/dutctl/commit/81ee7f65bfa6f0b7d0a267a1b6411c9c422964db))
* serial expect/send automation with monitor mode ([9f57498](https://github.com/BlindspotSoftware/dutctl/commit/9f57498b4ebf99cc1960015832986f059673020b))
* show device lock state in list output ([0d56523](https://github.com/BlindspotSoftware/dutctl/commit/0d56523cb29c1399bea6550917fa5f72237af9a7))


### Bug Fixes

* add missing newline to gpio-switch state output ([a0fbd64](https://github.com/BlindspotSoftware/dutctl/commit/a0fbd64cf607f0e817ac1f8dde29839ec50c4ef7))
* add plugdev group to dutagent ([e934e4c](https://github.com/BlindspotSoftware/dutctl/commit/e934e4c0dd0a5f88fc7251ace0e25b81d1831633))
* allow command templating without a passthrough module ([282989f](https://github.com/BlindspotSoftware/dutctl/commit/282989f5948bb7f94bb588865dd94957ca4c0945))
* broker does not treat io.EOF as error ([1588898](https://github.com/BlindspotSoftware/dutctl/commit/15888988dfdfef39270b3db5efbb31dc8b334042))
* carry the YAML line in reserved-command config errors ([d3ec27d](https://github.com/BlindspotSoftware/dutctl/commit/d3ec27dd02e9183cbb30618435581939ccee84df))
* clear serial expect pattern between runs ([#315](https://github.com/BlindspotSoftware/dutctl/issues/315)) ([b55455e](https://github.com/BlindspotSoftware/dutctl/commit/b55455e8afb9adca3226c702423b8629c1236e50))
* default nil formatter writers to os.Stdout/os.Stderr ([ed0c767](https://github.com/BlindspotSoftware/dutctl/commit/ed0c7672870e1509579f7b86cd10602e00336e3b))
* defer port opening to runtime in serial module ([fd417af](https://github.com/BlindspotSoftware/dutctl/commit/fd417af170850aec61e40d4bf74376b9b2d09124))
* distinguish in-use from locked in oneline output ([d1a279c](https://github.com/BlindspotSoftware/dutctl/commit/d1a279c365ce390f5338d77dc2e63482cb01c57f))
* don't cancel run context on stdin EOF in dutctl client ([cf7de77](https://github.com/BlindspotSoftware/dutctl/commit/cf7de77771b3bf142095cef3ab0cee89739f0a49))
* don't dial DUT in Init ([dadd3ae](https://github.com/BlindspotSoftware/dutctl/commit/dadd3aea87e653f999643a0b56232e71f872f77c))
* flush stale RX buffer on connect ([040d45c](https://github.com/BlindspotSoftware/dutctl/commit/040d45cf6d3893eb7beddd7e1b79d32358ccce03))
* guard session currentFile with a mutex ([e7ad90a](https://github.com/BlindspotSoftware/dutctl/commit/e7ad90a0c0bd9289d9420ce8e562e3996ca1bd4a))
* harden error handling and connect status-code mapping ([3772d17](https://github.com/BlindspotSoftware/dutctl/commit/3772d172f9abc7163d345af96cc1b812b27c0778))
* harden module Init/Deinit lifecycle ([7a6518f](https://github.com/BlindspotSoftware/dutctl/commit/7a6518ff4da213bc53d3658508d3231588ca90f3))
* initialize gpio-switch state to off on startup ([5dfd776](https://github.com/BlindspotSoftware/dutctl/commit/5dfd776ddf3059deb0d6aaf74e18f9e8fe181ef4))
* ipmi survives an unreachable or dropped BMC ([c59eac7](https://github.com/BlindspotSoftware/dutctl/commit/c59eac76b20d4a51b96b46defb53985077223c00))
* ipmi-example-cfg.yml ([2d61fc9](https://github.com/BlindspotSoftware/dutctl/commit/2d61fc9be5c8236283036447850370ddc143bbd3))
* make force an unlock keyword and reject malformed lock/unlock args ([7f550d9](https://github.com/BlindspotSoftware/dutctl/commit/7f550d90f8a2a045a2036e50e6d7c1a9e980cbc0))
* make GPIO Deinit safe to call without prior Init ([36c69c6](https://github.com/BlindspotSoftware/dutctl/commit/36c69c64bbe57ffe73866d94abbeecdda7836a86))
* prevent infinite recursion in Device.UnmarshalYAML ([af34a6e](https://github.com/BlindspotSoftware/dutctl/commit/af34a6e7d183f3a51251ccefc7f2aad8a65a23ce))
* publish the rpc header contract as pkg/headers ([0c9bc44](https://github.com/BlindspotSoftware/dutctl/commit/0c9bc4423c11c290bcf87ecab0649487f5f2f1a4))
* relay flash tool stdout/stderr to client ([78a623c](https://github.com/BlindspotSoftware/dutctl/commit/78a623cef29f786b2a158cb4262a4d34e4dcf601))
* release the Run auto-lock on panic and error paths ([8ebd06a](https://github.com/BlindspotSoftware/dutctl/commit/8ebd06aae373e6f3149121132b74ba353eeb22b4))
* remove exec paths for dpcmd and scripts execs ([80ee28a](https://github.com/BlindspotSoftware/dutctl/commit/80ee28add7b9b5abfb6507c90c94c9d66b8a79d0))
* remove extra newline for print messages ([afe31fe](https://github.com/BlindspotSoftware/dutctl/commit/afe31fe40513d431ab9ecf5cef24c9620d332255))
* require a named caller to lock or release a device ([6ec58af](https://github.com/BlindspotSoftware/dutctl/commit/6ec58af4a4274d6836d04b049a01185d9444b0df))
* stop ChanReader.Read dropping bytes across buffer and channel ([1ee4c9b](https://github.com/BlindspotSoftware/dutctl/commit/1ee4c9baee1b088154fd3b94cf1023ef88f8cd0a))
* stream bytes without waiting for newline ([6a7205c](https://github.com/BlindspotSoftware/dutctl/commit/6a7205c0e49194a9dd695562cd0579682b5f08cb))
* surface auto-locks in List so a busy device is not shown as free ([52603db](https://github.com/BlindspotSoftware/dutctl/commit/52603db3d12a5dcd739a7a6aaba509fa6ecaf39d))
* unblock module session I/O when its workers exit first ([c379dad](https://github.com/BlindspotSoftware/dutctl/commit/c379dad9f83316ed19f7d7100827d234bdcdf135))


### Documentation

* add missing modules to README and fix IPMI link ([b79eff2](https://github.com/BlindspotSoftware/dutctl/commit/b79eff2064daffff52eea72c10a7898fe6ea9876))
* add README and example config for dummy module ([6e1673f](https://github.com/BlindspotSoftware/dutctl/commit/6e1673f8e739a49c4c2d4df80ab984bc34c403b7))
* add release plan and tier public interface contract ([dd89933](https://github.com/BlindspotSoftware/dutctl/commit/dd899339492f7fc226c473bb399419ca2c72fa15))
* align doc comments with the Go style guide ([af25611](https://github.com/BlindspotSoftware/dutctl/commit/af256114f3f9e8a8b4c89749aeff32b332fa4a1f))
* explain module.Session interface ([3e9612e](https://github.com/BlindspotSoftware/dutctl/commit/3e9612eb677d904b3ea634c0d6a5f28e1afabcaf))
* fix several linting issues in markdown files ([1db2cfa](https://github.com/BlindspotSoftware/dutctl/commit/1db2cfa0a3890ba73bf7499a5a28ab73c63fd4ae))
* fix typos in stream and test fakes ([52d7e32](https://github.com/BlindspotSoftware/dutctl/commit/52d7e323ed8e4565bf2be5665ef082a63eeab684))
* fix typos, spelling and tables ([c1dbf9b](https://github.com/BlindspotSoftware/dutctl/commit/c1dbf9b840f91a3c6f22332a704839fe2374e2c6))
* pin go install commands to the released version ([557eeb9](https://github.com/BlindspotSoftware/dutctl/commit/557eeb967c5e5ff20abafe46856630674fea54c8))
* sanitize modules example configuration ([0479c66](https://github.com/BlindspotSoftware/dutctl/commit/0479c66eb96ab7e94208280eb87569779a834768))
* tidy example configs into canonical comment-free YAML ([1b7352d](https://github.com/BlindspotSoftware/dutctl/commit/1b7352d6371d8b474da37c0389de8782a83742a7))


### Other Work

* add Devlist.AllModules iterator and Find accessor ([ea584e0](https://github.com/BlindspotSoftware/dutctl/commit/ea584e0315b018271c17a4622e2b3feb7616d4d3))
* add editorconfig ([0fafe92](https://github.com/BlindspotSoftware/dutctl/commit/0fafe92495222ef58922a46ccbbf5f9ea7c3e9c5))
* add EM100_HOME env var into systemd service ([f8f28f0](https://github.com/BlindspotSoftware/dutctl/commit/f8f28f0d158ccb7f768596cb3d6ff70badd50ac8))
* add goreleaser config ([f156a48](https://github.com/BlindspotSoftware/dutctl/commit/f156a48c92f58f5a00dd04e2ca654b7cf948c83a))
* assert gpio switch state after Init and Run output format ([437fe4e](https://github.com/BlindspotSoftware/dutctl/commit/437fe4eadeda8bd3214d16f6a0bd91e74ee98012))
* broker worker lifecycle and error channel handling ([1da20f9](https://github.com/BlindspotSoftware/dutctl/commit/1da20f96be24b0506741e9960ca914920f60a722))
* broker.Start returns session and error channel ([b970bac](https://github.com/BlindspotSoftware/dutctl/commit/b970bac4554a4b4b087b44661b464866e123a760))
* bump actions/checkout from 4 to 5 ([ab84c81](https://github.com/BlindspotSoftware/dutctl/commit/ab84c8109330b5bea1247ebbe161d71e6ea442ff))
* bump actions/checkout from 5 to 6 ([3bb8551](https://github.com/BlindspotSoftware/dutctl/commit/3bb8551a2ef06a77ddd8b24f8e3ee00825d17714))
* bump actions/checkout from 6 to 7 ([083a322](https://github.com/BlindspotSoftware/dutctl/commit/083a322c3be0ee002a03675f731b74a55c3d3855))
* bump actions/checkout from 6 to 7 ([1c601b4](https://github.com/BlindspotSoftware/dutctl/commit/1c601b470f74fd05385894f6fed13e91b3f75d37))
* bump actions/checkout from 6 to 7 ([d49dfe0](https://github.com/BlindspotSoftware/dutctl/commit/d49dfe0bd0f53c9764ec0cb6a452783031baca12))
* bump actions/setup-go from 5 to 6 ([77b3beb](https://github.com/BlindspotSoftware/dutctl/commit/77b3beb4336d393ec08bcecfd3c38d44aa0af35e))
* bump actions/setup-go from 6 to 7 ([3ff8ae3](https://github.com/BlindspotSoftware/dutctl/commit/3ff8ae39803fc173c63400e69551d6400f5e8c80))
* bump actions/setup-node from 4 to 6 ([bd4e5f7](https://github.com/BlindspotSoftware/dutctl/commit/bd4e5f71f9ab340a78ef00f90b846adb77f75058))
* bump actions/setup-node from 6 to 7 ([2fa7f60](https://github.com/BlindspotSoftware/dutctl/commit/2fa7f60dc0915bd757d9aaed52306cf600332eed))
* bump connectrpc.com/connect from 1.18.1 to 1.19.1 ([323b013](https://github.com/BlindspotSoftware/dutctl/commit/323b013a9fab7357433e676ee2fa96aead0c8ee5))
* bump connectrpc.com/connect from 1.19.1 to 1.19.2 ([0fa7ce2](https://github.com/BlindspotSoftware/dutctl/commit/0fa7ce2143283e5bf3b5551e91caeed57ef5cf4d))
* bump connectrpc.com/connect from 1.19.2 to 1.20.0 ([710bbcd](https://github.com/BlindspotSoftware/dutctl/commit/710bbcd16264e62af932698a229f9be2f83f6286))
* bump github.com/bougou/go-ipmi from 0.7.7 to 0.7.8 ([d561eab](https://github.com/BlindspotSoftware/dutctl/commit/d561eab15674ea30f35f9667500bbf1d3a57f4d2))
* bump github.com/bougou/go-ipmi from 0.7.8 to 0.8.2 ([2a7da65](https://github.com/BlindspotSoftware/dutctl/commit/2a7da6522da80e5d27c0e8793e3e21014b7fe713))
* bump github.com/go-playground/validator/v10 ([4674844](https://github.com/BlindspotSoftware/dutctl/commit/46748448d3019b0545da7254ceed8ac0fea61cc3))
* bump github.com/go-playground/validator/v10 ([47e4c1f](https://github.com/BlindspotSoftware/dutctl/commit/47e4c1f4bae50ffcb185c17bc4f2a1d53ac71ded))
* bump github.com/go-playground/validator/v10 ([cabf73d](https://github.com/BlindspotSoftware/dutctl/commit/cabf73de494174285fbfd31428563d333b0aca78))
* bump github.com/go-playground/validator/v10 ([3f39f64](https://github.com/BlindspotSoftware/dutctl/commit/3f39f64ad88e227f90fcc05c37424d45704d40d6))
* bump github.com/go-playground/validator/v10 ([2293e9d](https://github.com/BlindspotSoftware/dutctl/commit/2293e9d6948eaf7221a0d5ba953ab1ef0c9c952b))
* bump go.bug.st/serial from 1.7.1 to 1.8.0 ([c5b2fbf](https://github.com/BlindspotSoftware/dutctl/commit/c5b2fbf4ebb62d88e38f8ad18731c5d5835dc54f))
* bump golang.org/x/crypto ([933701c](https://github.com/BlindspotSoftware/dutctl/commit/933701cdba424f312f490806e79d53038362d70b))
* bump golang.org/x/crypto from 0.45.0 to 0.46.0 ([4f262d8](https://github.com/BlindspotSoftware/dutctl/commit/4f262d8b8bc25e61345078e7ea9899bda7871021))
* bump golang.org/x/crypto from 0.46.0 to 0.47.0 ([e75f000](https://github.com/BlindspotSoftware/dutctl/commit/e75f00066bf5534b11053fedea87a3d44504f39d))
* bump golang.org/x/crypto from 0.49.0 to 0.50.0 ([073285c](https://github.com/BlindspotSoftware/dutctl/commit/073285c3b825d006f54fda298c13e11ab39fec08))
* bump golang.org/x/crypto from 0.50.0 to 0.51.0 ([18d6d9d](https://github.com/BlindspotSoftware/dutctl/commit/18d6d9dae193f4327b0128e5ab0ef1c445f0f998))
* bump golang.org/x/crypto from 0.51.0 to 0.53.0 ([c1ba946](https://github.com/BlindspotSoftware/dutctl/commit/c1ba946d644748b750c9d8adc4ca25bfb3e14bff))
* bump golang.org/x/crypto from 0.53.0 to 0.54.0 ([1ff7688](https://github.com/BlindspotSoftware/dutctl/commit/1ff7688edc002592eb6676135cf0d6cf1d746f34))
* bump golang.org/x/crypto from 0.54.0 to 0.55.0 ([53a48e3](https://github.com/BlindspotSoftware/dutctl/commit/53a48e397b834ee38cec89e1c20defc60aff8043))
* bump golang.org/x/mod from 0.36.0 to 0.38.0 ([285b4dc](https://github.com/BlindspotSoftware/dutctl/commit/285b4dccffdcc337c12d0118398acca1f2880802))
* bump golang.org/x/mod from 0.38.0 to 0.40.0 ([929d349](https://github.com/BlindspotSoftware/dutctl/commit/929d3494a2482465cf2d2df9df14c761467cc111))
* bump golang.org/x/net from 0.42.0 to 0.46.0 ([f11049e](https://github.com/BlindspotSoftware/dutctl/commit/f11049e60a6e014d8468f439bee386e68daafac7))
* bump golang.org/x/net from 0.46.0 to 0.47.0 ([da28691](https://github.com/BlindspotSoftware/dutctl/commit/da286913efed73be4d040ec932698ab4bb911474))
* bump golang.org/x/net from 0.47.0 to 0.48.0 ([bc399bd](https://github.com/BlindspotSoftware/dutctl/commit/bc399bd9f1bcc4c50d2598c446f30bd543c851e4))
* bump golang.org/x/net from 0.48.0 to 0.49.0 ([6e3aaa0](https://github.com/BlindspotSoftware/dutctl/commit/6e3aaa0a4fad081134579c208e528b2c004a6ae6))
* bump golang.org/x/net from 0.49.0 to 0.50.0 ([2dd0cbb](https://github.com/BlindspotSoftware/dutctl/commit/2dd0cbbca02b8546fe31d46217d687594b933c63))
* bump golang.org/x/net from 0.50.0 to 0.52.0 ([f7bc82f](https://github.com/BlindspotSoftware/dutctl/commit/f7bc82fce3521c02a298758777d1d9946fda04ce))
* bump golang.org/x/net from 0.52.0 to 0.53.0 ([00f4600](https://github.com/BlindspotSoftware/dutctl/commit/00f4600d8d33ed9dda3395ed98297358af23567f))
* bump golangci/golangci-lint-action from 8 to 9 ([244cb31](https://github.com/BlindspotSoftware/dutctl/commit/244cb3153fe60f6311163cd0ccb074a93a37c707))
* bump google.golang.org/protobuf from 1.36.10 to 1.36.11 ([4739d6b](https://github.com/BlindspotSoftware/dutctl/commit/4739d6b4f3e0b1c1739d0e67662aa8ff09c2b560))
* bump google.golang.org/protobuf from 1.36.11 to 1.36.12 ([1cc2f04](https://github.com/BlindspotSoftware/dutctl/commit/1cc2f040c53f7a8f6aac6c3dad43b899d21a7278))
* bump google.golang.org/protobuf from 1.36.6 to 1.36.10 ([e49cc65](https://github.com/BlindspotSoftware/dutctl/commit/e49cc6559ee3084f4aaf2093654044f96bf71e88))
* bump googleapis/release-please-action from 4 to 5 ([39a9a60](https://github.com/BlindspotSoftware/dutctl/commit/39a9a6034f722bee76510dc5116666ba1c369535))
* centralise command query logic into Command methods ([8175951](https://github.com/BlindspotSoftware/dutctl/commit/8175951389159d91d302958ee420ca5826b08979))
* change naming of dutagent config items ([f795b4c](https://github.com/BlindspotSoftware/dutctl/commit/f795b4cb3e45a48372265af8d6c28bb043693d32))
* clean up the ipmi module ([fcaf167](https://github.com/BlindspotSoftware/dutctl/commit/fcaf1675f0c7307a162af14989430b7093c6e7f2))
* copy locker.StatusAll entries as whole structs ([504ab3a](https://github.com/BlindspotSoftware/dutctl/commit/504ab3a435ab9458d81019d11a306f36050e22f4))
* cover dutagent/states ([b7ea4c4](https://github.com/BlindspotSoftware/dutctl/commit/b7ea4c4fe19648cf6214c8f32f9dad9a8103c90b))
* defer moduleErrCh channel init to FSM execution state ([4c01fd0](https://github.com/BlindspotSoftware/dutctl/commit/4c01fd04a705626201846e7d3b8062e07bd5e562))
* drop the vestigial reserved module-ID check ([7faff4a](https://github.com/BlindspotSoftware/dutctl/commit/7faff4a86bf8f0ca23e537be23574348b0fcdfd9))
* dutctl output formatter ([923f673](https://github.com/BlindspotSoftware/dutctl/commit/923f673ad62424d6aabc0833dc76f8a918a40705))
* early ctx cancellation in Run RPC ([7638b3b](https://github.com/BlindspotSoftware/dutctl/commit/7638b3ba86322400dda98e00a3f52668ae5ff65b))
* embed LockState in LockResponse and align proto naming ([e18f6b5](https://github.com/BlindspotSoftware/dutctl/commit/e18f6b5a17771e01146bb083d0a9e1a4fadc038b))
* extract compat policy and rpc wrapper from buildinfo ([6b12ae9](https://github.com/BlindspotSoftware/dutctl/commit/6b12ae9dcd68f820d453809ac937818acb40d5f9))
* fix flaky TestWaitModules by resolving race condition ([b98a7e3](https://github.com/BlindspotSoftware/dutctl/commit/b98a7e3c5e91e928540efd1eae0576fad8b70f3d))
* fix typo and improve logging in rpc handler ([53cac3a](https://github.com/BlindspotSoftware/dutctl/commit/53cac3a14cf7fb2d3acd5747ffbcdb567d4244be))
* group dutagent FSM states in own file ([f1014a4](https://github.com/BlindspotSoftware/dutctl/commit/f1014a4cca351d65338f7d0b1485d99d264d2d5e))
* harden broker tests for the race detector ([64a2363](https://github.com/BlindspotSoftware/dutctl/commit/64a236339a9d8232668c6b5422407f167d1a6432))
* ignore top-level taskfile.yml ([fad001d](https://github.com/BlindspotSoftware/dutctl/commit/fad001df1d86cd47513e2fb79d177d729d38eb2d))
* improve default output of dutctl ([46817ce](https://github.com/BlindspotSoftware/dutctl/commit/46817ce15923363133216170ab1d2b5b92af6199))
* make main module optional for commands ([2af85e7](https://github.com/BlindspotSoftware/dutctl/commit/2af85e79e7a108a2aee5ff26afce8171ff5c981f))
* model the locker around Holds with a Kind, not slots ([f14fb9b](https://github.com/BlindspotSoftware/dutctl/commit/f14fb9b5680e8dfdf82d86da713789f73dec264d))
* modules use session.Print/f/ln functions ([a5acb8f](https://github.com/BlindspotSoftware/dutctl/commit/a5acb8fca7a7499bbc7af76c03e47ad63e791c19))
* nFPM packaging ([9be7f4d](https://github.com/BlindspotSoftware/dutctl/commit/9be7f4dbc49fc9fc748ce06935619ce9a15f655d))
* remove check if filepath on dutctl matches with args ([9f625a4](https://github.com/BlindspotSoftware/dutctl/commit/9f625a41a4fe4c28300fc8ff886e9bfe4b5abaa3))
* remove retired Go Report Card badge from README ([c5bd585](https://github.com/BlindspotSoftware/dutctl/commit/c5bd5851392e762074fd5d0a57a2111f3ac570ce))
* rename "main module" to "passthrough" ([cdfeb52](https://github.com/BlindspotSoftware/dutctl/commit/cdfeb527ed5d86b59e7108df6ff6d3800b07476a))
* replace deprecated h2c package with net/http Protocols ([a85e0da](https://github.com/BlindspotSoftware/dutctl/commit/a85e0da9ba6a9914687847e19c6a73540bafb79c))
* resolve busy waiting in waitModules loop ([13b2ef7](https://github.com/BlindspotSoftware/dutctl/commit/13b2ef75ea3d111019c80da3ad259faf8de70f84))
* resolve caller identity through an internal/auth seam ([127adb5](https://github.com/BlindspotSoftware/dutctl/commit/127adb5bc17375b36f46a85505db063f6a37ccf8))
* run the suite under -race and fix the race it surfaced ([50680e0](https://github.com/BlindspotSoftware/dutctl/commit/50680e022929ef5bcd0945fdadd72de9fcbc5f75))
* send/receive synchronization in dutclient ([6f900f2](https://github.com/BlindspotSoftware/dutctl/commit/6f900f28bc6ebe01393a5972acdcfbf63aa27ba8))
* set prerelease versioning strategy ([4fac7a7](https://github.com/BlindspotSoftware/dutctl/commit/4fac7a7ff7dde57e674e63fdfe67a370220ec049))
* split internal/dutagent into locker and session packages ([0cda104](https://github.com/BlindspotSoftware/dutctl/commit/0cda1049405684276d04a6bbc12278455ce0623a))
* stop Dependabot applying ecosystem labels ([37aebae](https://github.com/BlindspotSoftware/dutctl/commit/37aebae92c5f76cc93747aae1b710333bee2b0af))
* thread context through module Init/Deinit lifecycle ([bab394a](https://github.com/BlindspotSoftware/dutctl/commit/bab394a7e22cd68763894fa4b831456f817efbd1))
* tune .gitignore ([4e9c943](https://github.com/BlindspotSoftware/dutctl/commit/4e9c94318d254e20a45278012c6c0831e62a16fd))
* unify broker and module channels to error-only pattern ([84e39d1](https://github.com/BlindspotSoftware/dutctl/commit/84e39d13f64aa4e7d11e4430168ad5e129925852))
* unify immediate writer selection across output formatters ([65464ba](https://github.com/BlindspotSoftware/dutctl/commit/65464bac57345b28d3e5600a5412e22e9c1e5222))
* update signoff signature in release-please-config ([bae6d59](https://github.com/BlindspotSoftware/dutctl/commit/bae6d599315d2bdf5764dc3a568e3b1d4d4916b6))
* use constants for flag usage strings ([ceb0bf6](https://github.com/BlindspotSoftware/dutctl/commit/ceb0bf68656752b7bee4139b33748e203364eca9))
* use dutagent.Stream as project wide RPC stream abstraction ([7c0fa17](https://github.com/BlindspotSoftware/dutctl/commit/7c0fa171608b56220f7617afdc15cbf7662fdf48))
* use string for config version field ([e8d9c0d](https://github.com/BlindspotSoftware/dutctl/commit/e8d9c0d249cd58873897f803d9bb2bab659b0fee))

## [1.0.0-alpha.1](https://github.com/BlindspotSoftware/dutctl/compare/v0.10.0...v1.0.0-alpha.1) (2025-07-27)


### Documentation

* clarify args field of dutagent config ([f7c0dca](https://github.com/BlindspotSoftware/dutctl/commit/f7c0dca49db11f39373b18136d940008fb9c464a))
* update README for pre-release ([e438733](https://github.com/BlindspotSoftware/dutctl/commit/e43873318484723198e5bb4ae2063237aa28f15e))


### Other Work

* add blank issue templates ([8b33468](https://github.com/BlindspotSoftware/dutctl/commit/8b33468a532558abb8a6d18bee30615c4eea8ba4))
* add CODE_OF_CONDUCT.md ([9c273fa](https://github.com/BlindspotSoftware/dutctl/commit/9c273faee5e93eb9949e3f29659e754f5b1bb431))
* add GOVERNANCE.md ([d02511e](https://github.com/BlindspotSoftware/dutctl/commit/d02511e498270dc5d38e867f3350bc93851770a1))
* add issue template for bugs ([4459842](https://github.com/BlindspotSoftware/dutctl/commit/4459842ec8ff1cbc6b43f6959750a1ff78df1caa))
* add issue templates for feature requests ([a8896b2](https://github.com/BlindspotSoftware/dutctl/commit/a8896b27fe90554c696c5fdbf096328e4f7a9022))
* create SECURITY.md ([c7f7ec1](https://github.com/BlindspotSoftware/dutctl/commit/c7f7ec104394b557fbed8cc7a744c16e7f661da3))
* fix release-please config ([32cf2e3](https://github.com/BlindspotSoftware/dutctl/commit/32cf2e32b02af543cddac769735352a016b0ef0e))
* set pre-release tag manually ([c46e090](https://github.com/BlindspotSoftware/dutctl/commit/c46e090af56ac651955f0bedb957e14109cc3f77))
* set release strategy to alpha pre-release ([a9792f7](https://github.com/BlindspotSoftware/dutctl/commit/a9792f7a24d84ccb149cc794b1287781a5839af7))
* update CONTRIBUTING.md ([8fc6586](https://github.com/BlindspotSoftware/dutctl/commit/8fc658614b09392677fe56eaa4301fcd544a0e8e))
* update DCO check ([49ed28f](https://github.com/BlindspotSoftware/dutctl/commit/49ed28fe720d87fa6da61f8203b33923ded8be4c))
* update license to 2025 ([25667d9](https://github.com/BlindspotSoftware/dutctl/commit/25667d9550fd941b9f5642678ca3d727d2a0b14d))

## [0.10.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.9.0...v0.10.0) (2025-07-20)


### Features

* dutagent provides flag to register with dutserver ([9bab513](https://github.com/BlindspotSoftware/dutctl/commit/9bab51376c634784a9b3622390ba50e4109734be))
* dutserver device registration ([21c1088](https://github.com/BlindspotSoftware/dutctl/commit/21c10882bf3d3539acc1bcc4cff00c79daa7999d))
* dutserver PoC (experimental) ([6b92edf](https://github.com/BlindspotSoftware/dutctl/commit/6b92edf468f480e70ba96e3690aa3d9f1b114fca))
* protobuf RelayService ([a406935](https://github.com/BlindspotSoftware/dutctl/commit/a40693505f9d01f4504d5ee66d9e862491a75aad))


### Documentation

* add DUT server information ([87faf07](https://github.com/BlindspotSoftware/dutctl/commit/87faf07d1c325c44b97e9fe29e5872f7ebeac6d0))

## [0.9.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.8.0...v0.9.0) (2025-07-20)


### Features

* version flag ([c3e04f4](https://github.com/BlindspotSoftware/dutctl/commit/c3e04f40ed993c30dd473230f085475f5cc80282))


### Other Work

* bump connectrpc.com/connect from 1.16.2 to 1.18.1 ([1d0fe99](https://github.com/BlindspotSoftware/dutctl/commit/1d0fe997e550b552a31a554910fca440163638b1))
* bump github.com/bougou/go-ipmi from 0.7.6 to 0.7.7 ([545d85c](https://github.com/BlindspotSoftware/dutctl/commit/545d85c1653bf784925634b7a7596f5b3129fb94))
* bump github.com/go-playground/validator/v10 ([ba24a08](https://github.com/BlindspotSoftware/dutctl/commit/ba24a0811cd26bd1531d7b88addd375ed8c44a4e))
* bump go version to 1.24 ([32aed17](https://github.com/BlindspotSoftware/dutctl/commit/32aed176c8ada72faa160dc5fcd245d13c9b5fdb))
* bump golang.org/x/crypto from 0.39.0 to 0.40.0 ([3948244](https://github.com/BlindspotSoftware/dutctl/commit/3948244842553cec38099cc9b64802a0af6f5b27))
* bump golang.org/x/net from 0.28.0 to 0.41.0 ([d121903](https://github.com/BlindspotSoftware/dutctl/commit/d121903dab7fc62f27bfab87c8efec6d446fbbab))
* bump golang.org/x/net from 0.41.0 to 0.42.0 ([bc911e1](https://github.com/BlindspotSoftware/dutctl/commit/bc911e128badbfe4f8eb033450a530dfc41de864))
* bump google.golang.org/protobuf from 1.34.2 to 1.36.6 ([5afb05a](https://github.com/BlindspotSoftware/dutctl/commit/5afb05ad2010756cf45840e10d6f4a09a1d71f34))
* create dependabot.yml ([828519b](https://github.com/BlindspotSoftware/dutctl/commit/828519be937a8e1b73976dfd1f6d8edf00a3e046))

## [0.8.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.7.0...v0.8.0) (2025-06-26)


### Features

* module flash ([f96db16](https://github.com/BlindspotSoftware/dutctl/commit/f96db1691387e092ccc6e236cba85e3e2a5ac797))

## [0.7.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.6.0...v0.7.0) (2025-06-26)


### Features

* module IPMI ([5b42fd2](https://github.com/BlindspotSoftware/dutctl/commit/5b42fd290880f6fd6e578143a4f524eb0d3ae3d7))
* module PDU ([9a99f2a](https://github.com/BlindspotSoftware/dutctl/commit/9a99f2a04b0299058be969be41c95d71f8ac8d37))


### Documentation

* fix link in README ([f07fbe2](https://github.com/BlindspotSoftware/dutctl/commit/f07fbe2c27a5e48a0915d6c8f0ab4a14e41560a8))
* fix typo in README.md ([a0f9ee0](https://github.com/BlindspotSoftware/dutctl/commit/a0f9ee0d6a569110953c23ced4c21a190cb60844))

## [0.6.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.5.0...v0.6.0) (2025-04-22)


### Features

* module serial ([738c176](https://github.com/BlindspotSoftware/dutctl/commit/738c176840cb8dd6b95935b75b3f12b85149161b))

## [0.5.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.4.0...v0.5.0) (2025-04-19)


### Features

* module ssh ([2adf2b4](https://github.com/BlindspotSoftware/dutctl/commit/2adf2b40bd5f528de78884cd5f05bf4917e485ac))

## [0.4.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.3.1...v0.4.0) (2025-04-03)


### Features

* module shell ([5ba103e](https://github.com/BlindspotSoftware/dutctl/commit/5ba103e0f9fb1e7f5666ea9e6143e7fb10f305ae))

## [0.3.1](https://github.com/BlindspotSoftware/dutctl/compare/v0.3.0...v0.3.1) (2025-03-31)


### Documentation

* add link for switch module in README ([455f4bc](https://github.com/BlindspotSoftware/dutctl/commit/455f4bc080f4069cb43c389bb196ea4b07366779))

## [0.3.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.2.0...v0.3.0) (2025-02-18)


### ⚠ BREAKING CHANGES

* `args` field of module object in dutagent config is now a string array.

### Features

* modules gpio.Button and gpio.Switch ([45d0e17](https://github.com/BlindspotSoftware/dutctl/commit/45d0e1707a00f60bf5f02162c7d7f15c04985679))


### Bug Fixes

* pass arguments to non-main modules as array ([dc2d224](https://github.com/BlindspotSoftware/dutctl/commit/dc2d224f5014cec742dbb207742121fcbc6eab84))


### Documentation

* improve dutagent config reference ([510e364](https://github.com/BlindspotSoftware/dutctl/commit/510e3646aa65e012ca12cfe457120ee1a68da6c0))
* update README for GPIO module support ([c781dc5](https://github.com/BlindspotSoftware/dutctl/commit/c781dc50e16c86bcfff910e5942164f6e8ecdb12))


### Other Work

* add internal/test pkg with module.Session mock ([a1af652](https://github.com/BlindspotSoftware/dutctl/commit/a1af652acec26a5147bdc248ed11578ae9278825))
* improve GPIO module backend abstraction ([7718ddf](https://github.com/BlindspotSoftware/dutctl/commit/7718ddff467e889c2e16b959e3b676172ee8ce55))

## [0.2.0](https://github.com/BlindspotSoftware/dutctl/compare/v0.1.0...v0.2.0) (2024-11-28)


### Features

* module agent.Status ([2635ca8](https://github.com/BlindspotSoftware/dutctl/commit/2635ca871c33a5a794b5c6161a8aaa17e099e212))
* module time.Wait ([3c26adb](https://github.com/BlindspotSoftware/dutctl/commit/3c26adb00086366b7ac9267ba6b76fc7cec01a1e))


### Bug Fixes

* quote module name in error message of module registration ([ad52156](https://github.com/BlindspotSoftware/dutctl/commit/ad521569755115b3af3bf165346d301a094181a9))
* remove pointer field in dut.ModuleConfig ([ff7cb6f](https://github.com/BlindspotSoftware/dutctl/commit/ff7cb6f4efe6ef586ab1d5a45d50f22fa66fbfab))


### Documentation

* add BSD-2 license text to non autogenerated go files ([a7748ed](https://github.com/BlindspotSoftware/dutctl/commit/a7748ed6ac749c5b73524266f65dc7ee3efb9492))
* fix typo in readme.md ([2e7d227](https://github.com/BlindspotSoftware/dutctl/commit/2e7d22797e04fc6376254e88584e065f1a956130))
* improve doc comments of the module interface ([39a7e7b](https://github.com/BlindspotSoftware/dutctl/commit/39a7e7b8d89d82400277b67368f5efda2b5133c9))
* improve usage message in dutctl ([eede31d](https://github.com/BlindspotSoftware/dutctl/commit/eede31ddcde939cde64cd45722cf4efbba460848))


### Other Work

* cover pkg/dut.Devlist ([992eac5](https://github.com/BlindspotSoftware/dutctl/commit/992eac50d323bb4a68155eae477a63663ba6e8fd))
* group module plug-in imports for dutagent ([f13ed70](https://github.com/BlindspotSoftware/dutctl/commit/f13ed70350ea43ff5eeb99c0875461e3b8b479b5))
* improve dutctl output format ([03208e5](https://github.com/BlindspotSoftware/dutctl/commit/03208e58dce96f084ef7f433a6716734dc874875))
* improve error handling on unregistered modules ([d7890d8](https://github.com/BlindspotSoftware/dutctl/commit/d7890d89260a0e5d716f1f354709262faeacf870))
* improve error messages in dutctl ([5a0130f](https://github.com/BlindspotSoftware/dutctl/commit/5a0130fad402f6e7248b94a7b06d2f4597869b42))
* improve queries to dut.Devlist ([be3345b](https://github.com/BlindspotSoftware/dutctl/commit/be3345b824b7ece558670a0976b5adddbbe6b07c))

## 0.1.0 (2024-09-26)


### Features

* add generated code for RPC service ([f3770a0](https://github.com/BlindspotSoftware/dutctl/commit/f3770a0199cbbfce477192c33995d659f0e9d562))
* add pkg/dut ([51027cc](https://github.com/BlindspotSoftware/dutctl/commit/51027ccb5d5471462afead94349a259a0cef72b9))
* add pkg/module with Module interface definition ([594224c](https://github.com/BlindspotSoftware/dutctl/commit/594224ce621fb2145f523975ccd47f29df3143ef))
* cli for dutagent ([1388faf](https://github.com/BlindspotSoftware/dutctl/commit/1388faf88d96cff39f3bb90caec0d9c505675b69))
* cli for dutctl ([80fc4bc](https://github.com/BlindspotSoftware/dutctl/commit/80fc4bc4022ab99a3338b5e0d8dde1bbfe5c8ceb))
* communication design: add 'Details'-RPC ([5c41ffa](https://github.com/BlindspotSoftware/dutctl/commit/5c41ffa32a927ef107d9f2080a38d4f1f2c0a879))
* draft command for dutctl ([8eed5d1](https://github.com/BlindspotSoftware/dutctl/commit/8eed5d176baf860abddc08b135c62cab20c4b545))
* draft commands for dutctl and dutagend ([5c80434](https://github.com/BlindspotSoftware/dutctl/commit/5c80434483ed619902b594793594af7adc6d219f))
* dutagent runs module de-init on clean-up ([64ecf79](https://github.com/BlindspotSoftware/dutctl/commit/64ecf79af24740c0e87ea04c12c86b6663786192))
* dutagent runs module init on startup ([c34757f](https://github.com/BlindspotSoftware/dutctl/commit/c34757f417935d145c5b4316c1d4cbefa8e87af8))
* dutctl: validate transmitted file names against cmdline content ([842ca42](https://github.com/BlindspotSoftware/dutctl/commit/842ca427dc7acf171e9f9e4c57da4561653e7044))
* file transfer between client and agent ([9b09125](https://github.com/BlindspotSoftware/dutctl/commit/9b0912557c09bff9e6aa9c63423aca0c746ec34c))
* multi-module support ([f3b5bb3](https://github.com/BlindspotSoftware/dutctl/commit/f3b5bb31679fcea294fc7b062c5b0c498b16987e))
* parse devices from YAML config ([62bad03](https://github.com/BlindspotSoftware/dutctl/commit/62bad0364c7f864aaf64bba51f902285dfc89b24))
* plug-in system for modules ([07f6338](https://github.com/BlindspotSoftware/dutctl/commit/07f6338c8daf5fac55fb9fe2ebcb9cfa94cfc663))
* protobuf spec ([21a406a](https://github.com/BlindspotSoftware/dutctl/commit/21a406ae0cfd0598a848d167e3b0ceadb36b8cdc))


### Bug Fixes

* chanio constructors return errors ([2737ff9](https://github.com/BlindspotSoftware/dutctl/commit/2737ff93f36ca1ea4a15f9ee8c40465eb3e72f88))
* dutagent example config: remove empty command ([d2a1f9c](https://github.com/BlindspotSoftware/dutctl/commit/d2a1f9ca20d5af8ce4a8925f8e8a8e4c740e89d3))
* dutagent module broker errors on bad file transfers ([8ca9292](https://github.com/BlindspotSoftware/dutctl/commit/8ca92925e0b9617cf0e95186cc87fcf5ac3730dd))
* synch terminiation of module execution ([83d6f65](https://github.com/BlindspotSoftware/dutctl/commit/83d6f6529f0ee673727581f0ed4d14cdbd5450ec))


### Documentation

* add flow charts for RPCs ([d624218](https://github.com/BlindspotSoftware/dutctl/commit/d6242183204273d06e150bc7fe55064f4f3bbf14))
* add golangci-lint to CONTRIBUTING.md ([2ffe20b](https://github.com/BlindspotSoftware/dutctl/commit/2ffe20bae7aafec751a12058c12e04cebe02f770))
* add NLNet logo to README.md ([9d0ce00](https://github.com/BlindspotSoftware/dutctl/commit/9d0ce006a4461fad434c0d3fb4861c16ed01e447))
* communication design ([33f2611](https://github.com/BlindspotSoftware/dutctl/commit/33f26114bd2edb0e641cf2f34825667a4f18e60d))
* finalize initial project documentation ([e90b05d](https://github.com/BlindspotSoftware/dutctl/commit/e90b05d7245ddb98ad41cbab2fac3f0d0d6c3c93))
* finalize module documentation ([d182e1f](https://github.com/BlindspotSoftware/dutctl/commit/d182e1fa84a44368cfc79e607a6937a7db0e3bfa))
* fine tune module guide ([db2c43e](https://github.com/BlindspotSoftware/dutctl/commit/db2c43ef97c4e006a5f761892c9c89f3400f662c))
* fix code block style ([f171a81](https://github.com/BlindspotSoftware/dutctl/commit/f171a81d782ff1e15a23f3428145d60aac05707a))
* fix reference in protobuf/README.md ([6cecfb2](https://github.com/BlindspotSoftware/dutctl/commit/6cecfb204258225898297d4695e7d22c3d53b14d))
* installation instructions in protobuf/README.md ([f338748](https://github.com/BlindspotSoftware/dutctl/commit/f338748f1ef0ae25c56da072a48e976e607aed56))
* update Contributing.md regarding conventional commits ([6d1f593](https://github.com/BlindspotSoftware/dutctl/commit/6d1f59345cd1927a0f7e56edbcd300e776b4ad13))
* update module docu ([c464e7b](https://github.com/BlindspotSoftware/dutctl/commit/c464e7b8b30d3a893c0c4977e0099d4589d9961a))
* update README ([c64effa](https://github.com/BlindspotSoftware/dutctl/commit/c64effa173aaa9a634b186f8f8a938b407504c88))


### Other Work

* adapt naming in dutctl.proto ([bad6d7e](https://github.com/BlindspotSoftware/dutctl/commit/bad6d7ec94ff3b023856fd174287b6563d314a52))
* add device list type to pkg/dut ([c2a6f40](https://github.com/BlindspotSoftware/dutctl/commit/c2a6f4021822de9e7b0424c68c4b5a997edab433))
* code style and linting ([69f623f](https://github.com/BlindspotSoftware/dutctl/commit/69f623f108d75ae231a56ca01a96090a34d10049))
* dutagent cli ([69c7d4e](https://github.com/BlindspotSoftware/dutctl/commit/69c7d4e129c1f78c09151cde9c6d4318f6811cc7))
* dutagent-to-module communication ([6b41105](https://github.com/BlindspotSoftware/dutctl/commit/6b4110525cb802d697fb60a1efafa49aa73067b8))
* dutagent's Run RPC handler being a state machine ([97e5343](https://github.com/BlindspotSoftware/dutctl/commit/97e5343206a359dbbd79970a45f74cfecd7bf680))


### Chore

* release 0.1.0 ([96f8ad7](https://github.com/BlindspotSoftware/dutctl/commit/96f8ad7e92b252f4ba5a567ea0fc7bad0ce3e7a4))
