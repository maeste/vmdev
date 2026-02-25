# Host Networking Setup

## Overview
Setup tap device and NAT to allow Firecracker VMs to access the internet through the host's network connection.

## Network Configuration
- **Tap Device**: tap0
- **Host IP**: 10.0.0.1/24
- **VM Network**: 10.0.0.0/24
- **Default Gateway**: Detected automatically (wlp0s20f3 in this case)

## Commands Executed

### Create tap device
```bash
sudo ip tuntap add tap0 mode tap user $USER
sudo ip link set tap0 up
sudo ip addr add 10.0.0.1/24 dev tap0
```

### Enable IP forwarding
```bash
sudo sysctl -w net.ipv4.ip_forward=1
```

### NAT and forwarding
```bash
sudo iptables -t nat -A POSTROUTING -o wlp0s20f3 -j MASQUERADE
sudo iptables -A FORWARD -i tap0 -o wlp0s20f3 -j ACCEPT
sudo iptables -A FORWARD -i wlp0s20f3 -o tap0 -m state --state ESTABLISHED,RELATED -j ACCEPT
```

## Automation Script
Use `scripts/setup-networking.sh` to set up or teardown:
```bash
# Setup
sudo ./scripts/setup-networking.sh

# Teardown
sudo ./scripts/setup-networking.sh --teardown
```

## Persistence After Reboot

### IP forwarding (permanent)
Add to `/etc/sysctl.conf`:
```
net.ipv4.ip_forward = 1
```

### iptables rules
Save current rules:
```bash
sudo iptables-save > /etc/iptables/rules.v4
```
Restore on boot (Fedora uses firewalld by default - see below).

### Fedora-specific
On Fedora, consider using firewalld instead:
```bash
sudo firewall-cmd --permanent --add-masquerade
sudo firewall-cmd --reload
```

## VM Network Configuration
The VM should be configured with:
- IP: 10.0.0.2/24
- Gateway: 10.0.0.1
- DNS: 8.8.8.8 (or host's DNS)

## Teardown
```bash
sudo ip link del tap0
sudo iptables -t nat -D POSTROUTING -o wlp0s20f3 -j MASQUERADE
sudo iptables -D FORWARD -i tap0 -o wlp0s20f3 -j ACCEPT
sudo iptables -D FORWARD -i wlp0s20f3 -o tap0 -m state --state ESTABLISHED,RELATED -j ACCEPT
```
Or use: `sudo ./scripts/setup-networking.sh --teardown`
