# OpenStack Go API Client

## Overview

This project demonstrates how to work with OpenStack API using Go.
It performs authentication via Keystone and creates a virtual machine using Nova API.

---

## Requirements

* Go 1.24
* OpenStack environment (DevStack or similar)
* Access to Keystone and Nova endpoints
* Configured OpenStack resources (image, flavor, network)

---

## Getting Started

Clone the repository:

```bash
git clone git@github.com:Neket27/openstack-configuring-vm.git
cd openstack-configuring-vm
```

Install dependencies:

```bash
go mod tidy
```

---

## Configuration

The application supports **two ways** to pass parameters:

---

## Option 1: Environment Variables (.env)

Create a `.env` file in the project root:

```env
# =============================================================================
# OpenStack CLI Configuration
# =============================================================================

OS_AUTH_URL=http://localhost:5000/v3
OS_USERNAME=admin
OS_PASSWORD=your_password
OS_PROJECT_NAME=admin

OS_COMPUTE_URL=http://localhost:8774/v2.1

OS_IMAGE_ID=your_image_id
OS_FLAVOR_ID=your_flavor_id
OS_NETWORK_ID=your_network_id

OS_VM_NAME=go-api-vm

APP_TIMEOUT_SEC=30
```

The application will automatically load `.env` using `godotenv`.

---

## Option 2: Command Line Flags

You can pass parameters directly via CLI flags:

```bash
go run main.go \
  -user admin \
  -password your_password \
  -project admin \
  -image <IMAGE_ID> \
  -flavor <FLAVOR_ID> \
  -network <NETWORK_ID> \
  -name my-vm \
  -timeout 30
```

---

## Configuration Priority

Parameters are applied in the following order:

1. Default values
2. Environment variables (.env)
3. Command line flags (highest priority)

---

## Required Parameters

The following parameters must be provided:

* `OS_PASSWORD` or `-password`
* `OS_IMAGE_ID` or `-image`
* `OS_FLAVOR_ID` or `-flavor`
* `OS_NETWORK_ID` or `-network`

If missing, the application will return an error.

---

## Getting Resource IDs

Use OpenStack CLI to retrieve required IDs:

```bash
openstack image list
openstack flavor list
openstack network list
```

---

## Running the Application

### Using .env

```bash
go run main.go
```

### Using flags

```bash
go run main.go -user admin -password pass -image xxx -flavor xxx -network xxx
```

## What the Application Does

1. Authenticates in Keystone
2. Retrieves token from `X-Subject-Token` header
3. Uses token to access Nova API
4. Creates a virtual machine

---



## Notes

* Default Keystone URL: `http://localhost:5000/v3`
* Default Nova URL: `http://localhost:8774/v2.1`
* Default domain: `default`
* Flags override environment variables

---
