# ovh-ip-failover

A simple command-line tool written in Go that allows you to check and trigger the failover of an IP block at OVH to a specific dedicated server.

This script uses the OVH API through the official `go-ovh` SDK.

---

## Features

- Checks whether an IP block can be moved to a given service (dedicated server)
- Retrieves and displays the current routing destination of the IP
- Avoids unnecessary operations if the IP is already routed to the target service
- Submits an IP move (failover) request to the OVH API

---

## Installation

Make sure you have **Go 1.18+** installed:

```bash
git clone https://github.com/<username>/ovh-ip-failover.git
cd ovh-ip-failover
go build -o ovh-ip-failover
```

---

## OVH Configuration

The script uses the OVH client configured for the `ovh-eu` endpoint.
Before running it, you must configure your OVH API credentials.

Create a file `~/.ovh.conf` (or `/etc/ovh.conf`):

```ini
[default]
endpoint=ovh-eu

[ovh-eu]
application_key=YOUR_APP_KEY
application_secret=YOUR_APP_SECRET
consumer_key=YOUR_CONSUMER_KEY
```

Generate your credentials here:
[https://eu.api.ovh.com/createToken/](https://eu.api.ovh.com/createToken/)

---

## Usage

Syntax:

```bash
./ovh-ip-failover <ip_block> <service_name>
```

Example:

```bash
./ovh-ip-failover 5.6.7.8 ns123456789.ip-5-6-7-8.eu
```

The script will:

1. Verify that the IP can be moved to the target service
2. Display the current routing information
3. Move the IP if required

---

## Example Output

```
IP 5.6.7.8 is currently routed to ns987654321.ip-5-6-7-8.eu
Routing IP 5.6.7.8 to ns123456789.ip-5-6-7-8.eu...
The request to move IP 5.6.7.8 to ns123456789.ip-5-6-7-8.eu has been successfully submitted.
```

---

## Notes and Limitations

- The script requires the `github.com/ovh/go-ovh/ovh` SDK.
- The following OVH API permissions are required:
  - GET `/ip/*`
  - GET `/dedicated/server/*/ipCanBeMovedTo`
  - POST `/dedicated/server/*/ipMove`

- IP move operations may take several seconds or minutes to be fully applied on OVH side.

---

## Development

Run the tool without compiling:

```bash
go run main.go <ip_block> <service_name>
```

---

## License

This project is released under the MIT license.
