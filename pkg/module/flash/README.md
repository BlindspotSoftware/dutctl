The _flash_ package provides a single module:

# Flash

Read or write the SPI flash on the DUT.

```
ARGUMENTS:
	[read | write] <image>

For read operation, <image> sets the filepath the read image is saved at the client.
For write operation, <image> is the local filepath to the image at the client.

```

This module is a wrapper around a flasher tool on the _dutagent_. Supported tools: _flashrom_, _flashprog_, _dpcmd_.
The flasher tool must be installed on the _dutagent_, and suitable flasher hardware must be hooked up to the DUT.
Functionality is tested with DediProg programmers.

While a run lasts, the image is kept on the _dutagent_ in a directory of its own under the temporary directory (`$TMPDIR`, `/tmp` if unset), which the run removes when it ends. Flash runs that overlap never see each other's image. The temporary directory needs room for the images of all flash runs at once; on a `tmpfs` that room is RAM.

See [flash-example-cfg.yml](./flash-example-cfg.yml) for examples.

## Configuration Options

| Option     | Value  | Description                                                                                       |
|------------|--------|---------------------------------------------------------------------------------------------------|
| tool       | string | Path to the flasher tool binary on the _dutagent_. Supported: flashrom, flashprog, dpcmd. |
| programmer | string | Specifics of the flasher hardware. For flashrom/flashprog: programmer name (e.g., "dediprog"). For dpcmd: (Optional) USB device number. Required for flashrom/flashprog, optional for dpcmd. See the respective flash-tool documentation for supported values. |
| writemode  | string | Only for dpcmd: how an image is written, `auto` (default), `batch` or `prog`. See [Write modes](#write-modes). Setting it for flashrom/flashprog is an error. |

## Write modes

SPI flash is erased in whole sectors to all ones, and programming can only turn ones into zeros: data written over
data that was not erased comes out garbled. A write therefore decides what to erase. dpcmd lets the configuration
choose with `writemode`:

| writemode        | dpcmd flag | What a write does                                                                                     |
|------------------|------------|-------------------------------------------------------------------------------------------------------|
| `auto` (default) | `-u`       | Reads the chip, compares it with the image, and erases and programs only the sectors that differ. Fast for small changes; the chip beyond the image keeps its contents. |
| `batch`          | `-z`       | Checks whether the chip is blank, erases the whole chip, and programs the whole image from address 0. For a chip in an unknown state or a known-good full image. |
| `prog`           | `-p`       | Programs the image without erasing. Only for a chip that was erased beforehand.                       |

flashrom and flashprog have no such choice: they always write with `-w`, and erase only the blocks that differ.

The module runs these command lines, `<image>` being the image's copy on the _dutagent_:

| Tool                | read                              | write                                         |
|---------------------|-----------------------------------|-----------------------------------------------|
| flashrom, flashprog | `<tool> -p <programmer> -r <image>` | `<tool> -p <programmer> -w <image>`             |
| dpcmd               | `dpcmd [--device <n>] -r <image>` | `dpcmd [--device <n>] -u\|-z\|-p <image>`, by `writemode` |
