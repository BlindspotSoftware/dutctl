# DUT Agent Configuration

The _DUT Agent_ is configured by a YAML configuration file.

The configuration mainly consists of a list of devices connected to an agent and a list of the _Commands_ available
for those devices. Commands are meant to be the high-level tasks you want to perform on the device, e.g.
"Flash the firmware with the given image." To achieve this high-level task, commands can be built up of one or multiple
_Modules_. Modules represent the basic operations and represent the actual implementation for the hardware interaction.
The implementation of a Module determines its capabilities and also exposes information on how to use and configure it.

The DUT Control project offers a collection of Module implementations but also allows for easy integration of [custom modules](./module_guide.md).
Often a _Command_ can consist of only one _Module_ to get the job done, e.g., power cycles the device. But in some cases
like the flash example mentioned earlier, eventually it is mandatory to toggle some GPIOs before doing the actual SPI flash
operation. In this case the command is built up of a Module dealing with GPIO manipulation and a Module performing a
flash writing with a specific programmer.
Commands support three approaches for arguments: static values, passthrough modules that receive all runtime arguments directly, and command-level argument templating that distributes named arguments to modules via template syntax (see [Command Argument Templating](./command-arg-templating.md)).

## DUT Agent Configuration Schema

| Attribute | Type                          | Default | Description                                                      | Mandatory |
|-----------|-------------------------------|---------|------------------------------------------------------------------|-----------|
| version   | string                        |         | Version of this config schema. dutagent does not check it.       | no        |
| devices   | map[string] [Device](#device) |         | Devices-under-test (DUTs) connected to this agent, keyed by name | yes       |

### Device

| Attribute | Type                             | Default | Description                                                                                                                                           | Mandatory |
|-----------|----------------------------------|---------|-------------------------------------------------------------------------------------------------------------------------------------------------------|-----------|
| desc      | string                           |         | Device description, shown next to the device in `dutctl list`. May be used to state technical details which are important when working with this DUT. | no        |
| cmds      | map[string] [Command](#commands) |         | Available device commands, keyed by name. Commands are the high level tasks that can be performed on the device.                                      | yes       |

### Commands

| Attribute   | Type                 | Default | Description                                                                                                                                                                                                                                                                                                                                                                                                                                            | Mandatory |
|-------------|----------------------|---------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------|
| desc        | string               |         | Command description, shown next to the command in `dutctl <device>` and before the help in `dutctl <device> <command> help`                                                                                                                                                                                                                                                                                                                            | no        |
| uses     | [] [Module](#module) |         | A command may be composed of multiple steps to achieve its purpose. The list of modules represent these steps. The order of this list is important. At most one module may be set as the passthrough module. If a passthrough module is present, all arguments to the command are passed to it, and its usage information is used as the command help text. | yes       |
| args        | [][Argument](#command-arguments) |         | Named arguments that can be passed to the command at runtime and distributed to modules via template syntax. Arguments are mapped positionally in declaration order. **Cannot be used with passthrough modules** - use one or the other.                                                                                                                                                         | no        |

### Command Arguments

Command arguments define named parameters that can be passed at runtime and distributed to modules via template syntax.

| Attribute | Type   | Default | Description                          | Mandatory |
|-----------|--------|---------|--------------------------------------|-----------|
| name      | string |         | Argument name (used in templates)    | yes       |
| desc      | string |         | Human-readable argument description  | no        |

### Module

| Attribute | Type           | Default | Description                                                                                                                                                                                        | Mandatory                         |
|-----------|----------------|---------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------|
| module    | string         |         | ID of the module to use, for example `gpio-switch`.                                                                                                                                                | yes                               |
| passthrough      | bool           | false   | Marks this module as the passthrough module. All runtime arguments to a command are passed to its passthrough module. The passthrough module's usage information is also used as the command help text. | 0 or 1 times per command          |
| args      | []string       | nil     | Fixed arguments of a module that is **not** a command's passthrough module. They may reference declared command arguments as `${name}`, which are replaced with the runtime values. | no, only applies if `passthrough` is not set |
| with   | map[string]any |         | A module can be configured via key-value pairs. The type of the value is generic and depends on the implementation of the module.                                                                  | no, depends on the module         |

> [!IMPORTANT]  
> Refer to `with` keys of a module in all-lowercase representation of the module's exported fields.
> See the respective module's documentation for details.

### Example config file

See [demo-example-cfg.yml](../pkg/module/demo/demo-example-cfg.yml), the configuration of the demo modules: commands of
one module each on the device `agent`, and commands of several modules, with fixed, declared and passed through
arguments and module options, on the simulated `demo-board`.
