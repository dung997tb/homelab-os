# Cài đặt

[中文](INSTALL.md) | [English](INSTALL.en.md) | Tiếng Việt

Bạn cần Go 1.26, Node.js 26, pnpm và python3 trên máy tính, và quyền truy cập `root` trên gateway bằng khóa SSH.

1. Gắn ổ dữ liệu trên gateway tại `/mnt/nvme-docker` và tạo thư mục:

   ```sh
   ssh root@<gateway> mkdir -p /mnt/nvme-docker/apps/hl-home
   ```

2. Mô tả mạng của bạn trong `site.json`. Bắt đầu từ [ví dụ](../agent/site.example.json) và [tài liệu tham chiếu](../agent/SITE_CONFIG.md):

   ```sh
   cp agent/site.example.json site.json    # sửa nó, git bỏ qua file này
   scp -O site.json root@<gateway>:/mnt/nvme-docker/apps/hl-home/
   ssh root@<gateway> chmod 600 /mnt/nvme-docker/apps/hl-home/site.json
   ```

3. Cài đặt. Script sẽ hỏi mật khẩu bảng điều khiển:

   ```sh
   pnpm install --frozen-lockfile
   ./deploy/deploy-from-mac.sh <gateway> --init
   ```

4. Bật HTTPS. Trong `/mnt/nvme-docker/apps/hl-home/deploy` trên gateway, sao chép `.env.example` thành `.env`, điền vào, rồi chạy:

   ```sh
   docker compose up -d caddy-tls
   ```

Script đọc kiến trúc CPU của gateway và build cho x86-64 hoặc arm64.

Để cập nhật, chạy `./deploy/deploy-from-mac.sh <gateway>`. Nó kiểm thử và build trước, và khôi phục phiên bản cũ nếu bản mới không qua kiểm tra. Để dùng thư mục khác, đặt `HL_APP_DIR` và `HL_DATA_MOUNT` ở mọi lần chạy.

## Gateway arm64

Cả hai dịch vụ của bảng điều khiển chỉ khởi động với các giới hạn cgroup v2 `cpu`, `memory` và `pids`. Thiếu chúng, script dừng trước khi cài bất cứ thứ gì. Kiểm tra trên gateway trước:

```sh
cat /sys/fs/cgroup/cgroup.controllers       # kernel cung cấp
cat /sys/fs/cgroup/cgroup.subtree_control   # đã bật
```

1. Không có `memory` ở dòng đầu: kernel Raspberry Pi tắt nó theo mặc định. Thêm `cgroup_enable=memory` vào cuối dòng trong `/boot/cmdline.txt`, không xuống dòng, rồi khởi động lại gateway. Việc khởi động lại cắt mạng, nên sao lưu file này trước khi sửa.
2. Thiếu thứ gì đó ở dòng thứ hai: chạy lệnh dưới đây. Cũng đặt nó trước `exit 0` trong `/etc/rc.local`, nếu không sẽ mất sau khi khởi động lại.

   ```sh
   echo "+cpu +memory +pids" > /sys/fs/cgroup/cgroup.subtree_control
   ```

Bảng điều khiển đọc interface `wan` từ netifd của OpenWrt. Nó lấy mẫu lưu lượng trên `device` và dùng `l3_device` khi thiếu `device`. Chạy `ubus call network.interface.wan status` để kiểm tra cổng nào đang dùng.
