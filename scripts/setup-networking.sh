#!/bin/bash
# setup-networking.sh - Setup tap device and NAT for Firecracker VMs
#
# Usage: sudo ./setup-networking.sh
# Teardown: sudo ./setup-networking.sh --teardown
#
# This script creates a tap device (tap0) and configures NAT
# to allow VMs to access the internet via the host's network interface.

set -e

NETWORK="10.0.0.0/24"
TAP_DEVICE="tap0"
HOST_IP="10.0.0.1"
# Detect default interface
DEFAULT_IFACE=$(ip route show default | awk '/default/ {print $5}' | head -1)

teardown() {
    echo "Tearing down networking..."
    ip link del "$TAP_DEVICE" 2>/dev/null || true
    iptables -t nat -D POSTROUTING -o "$DEFAULT_IFACE" -j MASQUERADE 2>/dev/null || true
    iptables -D FORWARD -i "$TAP_DEVICE" -o "$DEFAULT_IFACE" -j ACCEPT 2>/dev/null || true
    iptables -D FORWARD -i "$DEFAULT_IFACE" -o "$TAP_DEVICE" -m state --state ESTABLISHED,RELATED -j ACCEPT 2>/dev/null || true
    echo "Done."
    exit 0
}

if [[ "$1" == "--teardown" ]]; then
    teardown
fi

if [[ $EUID -ne 0 ]]; then
    echo "This script must be run as root (use sudo)"
    exit 1
fi

echo "Setting up networking for Firecracker VMs..."
echo "Using default interface: $DEFAULT_IFACE"

# Create tap device
if ! ip link show "$TAP_DEVICE" > /dev/null 2>&1; then
    echo "Creating tap device: $TAP_DEVICE"
    ip tuntap add "$TAP_DEVICE" mode tap
else
    echo "Tap device $TAP_DEVICE already exists"
fi

# Configure tap device
ip link set "$TAP_DEVICE" up
ip addr add "$HOST_IP/24" dev "$TAP_DEVICE"

# Enable IP forwarding
echo "Enabling IP forwarding..."
sysctl -w net.ipv4.ip_forward=1 > /dev/null

# Configure NAT
echo "Setting up NAT..."
iptables -t nat -C POSTROUTING -o "$DEFAULT_IFACE" -j MASQUERADE 2>/dev/null || \
    iptables -t nat -A POSTROUTING -o "$DEFAULT_IFACE" -j MASQUERADE

iptables -C FORWARD -i "$TAP_DEVICE" -o "$DEFAULT_IFACE" -j ACCEPT 2>/dev/null || \
    iptables -A FORWARD -i "$TAP_DEVICE" -o "$DEFAULT_IFACE" -j ACCEPT

iptables -C FORWARD -i "$DEFAULT_IFACE" -o "$TAP_DEVICE" -m state --state ESTABLISHED,RELATED -j ACCEPT 2>/dev/null || \
    iptables -A FORWARD -i "$DEFAULT_IFACE" -o "$TAP_DEVICE" -m state --state ESTABLISHED,RELATED -j ACCEPT

echo "Networking setup complete!"
echo "  TAP device: $TAP_DEVICE"
echo "  Host IP: $HOST_IP"
echo "  VM network: $NETWORK"
echo ""
echo "To teardown: sudo $0 --teardown"
