# Build Process Automation

A DevOps tool for automating Docker build processes by generating Dockerfiles from JSON configuration files using Go templates.

## Overview

This tool reads a JSON configuration file containing service information and Docker build instructions, then processes a Dockerfile template to generate a customized Dockerfile for your service.

## Features

- **Template-based Dockerfile generation**: Uses Go templates for flexible Dockerfile creation
- **JSON configuration**: Simple JSON format for defining build parameters
- **Configurable build commands**: Support for pre-install, install, and post-install commands
- **Service metadata**: Define service name and type in configuration
- **Command-line interface**: Easy-to-use CLI with configurable options

## Installation

### Prerequisites
```bash
go install github.com/TheChirag356/buildautomation
```

### Build from source
```bash
git clone https://github.com/TheChirag356/buildprocessautomation.git
cd buildprocessautomation
go mod download
go build -o buildprocess .
```

## Usage

### Basic Usage
```bash
./buildprocess
```

### Custom Configuration File
```bash
./buildprocess -config path/to/your/build.json
```

### Command Line Options
- `-config`: Path to JSON configuration file (default: `./build.json`)

## Configuration

### JSON Configuration Format

Create a `build.json` file with the following structure:

```json
{
  "ServiceName": "your-service-name",
  "ServiceType": "frontend|backend|api|etc",
  "Dockerfile": {
    "InstallCommand": "RUN go mod download|npm ci",
    "PreInstallCommands": [
      "COPY somefile somefile",
      "RUN chmod +x somefile"
    ],
    "PostInstallCommands": [
      "RUN echo 'Build completed!'",
      "EXPOSE 8080"
    ]
  }
}
```

### Configuration Fields

- **ServiceName**: Name of your service (used as environment variable in Docker)
- **ServiceType**: Type of service (used as environment variable in Docker)
- **Dockerfile.InstallCommand**: Main installation command
- **Dockerfile.PreInstallCommands**: Array of commands to run before installation
- **Dockerfile.PostInstallCommands**: Array of commands to run after installation

## Template Structure

The tool uses a Dockerfile template located at `templates/Dockerfile`. The template supports:

- Service name and type as environment variables
- Dynamic command insertion using Go template syntax
- Looping through command arrays
- Conditional logic support

### Example Template Output

Given the example configuration above, the generated Dockerfile will be:

```dockerfile
FROM alpine:latest

ENV SERVICE_NAME "your-service-name"
ENV SERVICE_TYPE "frontend"

COPY myfile myfile
RUN chmod +x myfile

RUN go mod download

RUN echo 'Build completed!'
EXPOSE 8080

RUN "/bin/bash"
```

## Project Structure

```
buildprocessautomation/
├── main.go              # Main application logic
├── build.json           # Example configuration file
├── go.mod              # Go module definition
├── templates/
│   └── Dockerfile      # Dockerfile template
└── README.md           # This file
```

## How It Works

1. **Configuration Loading**: Reads the JSON configuration file (default: `build.json`)
2. **Template Processing**: Loads the Dockerfile template from `templates/Dockerfile`
3. **Template Execution**: Processes the template with configuration data using Go's `text/template` package
4. **Dockerfile Generation**: Creates a new `Dockerfile` in the current directory

## Error Handling

The application includes comprehensive error handling for:
- Missing or invalid configuration files
- Template parsing errors
- File I/O operations
- JSON unmarshaling issues

All errors are logged with descriptive messages before the application exits.

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is open source and available under the MIT License.

## Author

[Github - TheChirag356](https://github.com/TheChirag356)
[Twitter - @chiragkun](https://x.com/chiragkun)

## Support

For issues and questions, please open an issue on the GitHub repository.