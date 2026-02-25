# Test Boot Results

## Date
2026-02-25

## Configuration Used
```json
{
  "boot-source": {
    "kernel_image_path": "/home/maeste/project/vmdev/assets/kernel/vmlinux",
    "boot_args": "console=ttyS0 reboot=k panic=1 ip=10.0.0.2::10.0.0.1:255.255.255.0::eth0:off"
  },
  "drives": [
    {
      "drive_id": "rootfs",
      "path_on_host": "/home/maeste/project/vmdev/assets/rootfs/rootfs.squashfs",
      "is_read_only": true,
      "is_root_device": true
    }
  ],
  "network-interfaces": [
    {
      "iface_id": "eth0",
      "host_dev_name": "tap0",
      "guest_mac": "06:00:00:00:00:01"
    }
  ],
  "machine-config": {
    "vcpu_count": 1,
    "mem_size_mib": 512
  }
}
```

## Test Results
- **Boot Time**: ~2 seconds to kernel prompt
- **Host → VM Ping**: ✅ Working (0.584ms)
- **SSH Access**: ✅ Working (vmdev/vmdev)
- **Basic Commands**: ✅ Working (ls, uname)
- **VM → Internet**: Not tested (minimal rootfs without curl/ping)

## Observations
- Kernel version: 6.1.155+ (Ubuntu kernel)
- VM runs on KVM hypervisor
- Network via virtio_net
- Rootfs squashfs mounted as expected
