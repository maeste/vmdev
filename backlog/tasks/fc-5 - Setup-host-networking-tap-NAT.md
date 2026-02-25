---
id: FC-5
title: Setup host networking (tap + NAT)
status: Done
assignee: []
created_date: '2026-02-24 21:09'
updated_date: '2026-02-25 14:14'
labels: []
milestone: m-0
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
## Implementation Plan

### Step 1: Check prerequisites
- Check if iproute2 is installed: `which ip`
- Check if iptables is available: `which iptables`

### Step 2: Create tap device
- Create tap0: `ip tuntap add tap0 mode tap user $USER`
- Bring up: `ip link set tap0 up`
- Assign IP: `ip addr add 10.0.0.1/24 dev tap0`

### Step 3: Configure IP forwarding
- Enable IPv4 forwarding: `sudo sysctl -w net.ipv4.ip_forward=1`
- Make persistent: Add to /etc/sysctl.conf

### Step 4: Setup NAT
- Add NAT rule: `sudo iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE`
- Allow traffic from tap: `sudo iptables -A FORWARD -i tap0 -o eth0 -j ACCEPT`
- Allow established: `sudo iptables -A FORWARD -i eth0 -o tap0 -m state --state ESTABLISHED,RELATED -j ACCEPT`

### Step 5: Create automation script
- Create ~/vmdev/scripts/setup-networking.sh
- Make executable: `chmod +x`
- Document usage in script header

### Step 6: Document configuration
- Create ~/vmdev/docs/setup/networking.md with:
  - All commands executed
  - IP configuration used
  - How to persist after reboot
  - How to teardown

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tap0 device exists and is UP
- [ ] #2 Host can ping 10.0.0.2 (VM default IP)
- [ ] #3 VM can ping 8.8.8.8 (internet)
- [ ] #4 Host can SSH to VM on port 22
<!-- SECTION:DESCRIPTION:END -->
<!-- AC:END -->
