# Báo cáo hoàn tất: khảo sát và nâng cấp bảo mật MODX MODPC

## Phạm vi

- Đã kiểm kê tham chiếu `AutoPro250_v028.zip` theo metadata và định dạng tệp, không chạy EXE/DLL trong gói.
- Đã ghi nhận inventory, phân tích định dạng IL2CPP/Unity, DLL/EXE/tài nguyên, tái dựng chức năng ở mức có thể xác minh, đề xuất kiến trúc, dependency map, feature parity, và kế hoạch triển khai trong các báo cáo 01–12.
- Đã hoàn thành P0 về lưu trữ mật khẩu và truyền mật khẩu đăng nhập cho ứng dụng hiện tại.

## Thay đổi chính

- Mật khẩu được mã hóa bằng AES-256-GCM, nonce ngẫu nhiên và envelope có phiên bản; khóa được bảo vệ bằng Windows DPAPI theo user hiện tại.
- Mật khẩu legacy 3DES chỉ còn dùng để giải mã trong migration. Migration tạo backup SQLite, kiểm tra dữ liệu sau mã hóa, ghi vault trước rồi mới thay giá trị trong SQLite bằng marker.
- Ghi vault và khóa dùng tệp tạm/replace nguyên tử; journal hỗ trợ phục hồi reset ID nếu gián đoạn giữa cập nhật vault và cơ sở dữ liệu.
- UI có lựa chọn chế độ mật khẩu thường/mã hóa và thao tác nhập/xuất ciphertext; dữ liệu xuất bị ràng buộc với Windows user/device.
- Mật khẩu đăng nhập không còn nằm trong command line của tiến trình game. Launcher truyền secret qua Windows named pipe cục bộ; client Unity đọc thông điệp có framing độ dài.

## Kiểm tra

- `go test -count=1 ./...`: đạt trên Windows, bao gồm kiểm thử DPAPI, migration, sai khóa/tamper, journal phục hồi, và kiểm tra secret không nằm trong command arguments.
- `go vet ./...`: đạt.
- Windows production build với tags `desktop,production`: đạt; binary kiểm tra được tạo trong thư mục Temp, không đưa vào repo.
- `git diff --check`: đạt ở lần kiểm tra trước build.
- Chưa build được Unity client: Unity Editor phiên bản 2022.3.62f2 không có trong môi trường.

## Giới hạn

- Chưa giải mã được logic IL2CPP native hay enumerate đầy đủ method; các công cụ Cpp2IL/Il2CppDumper/Ghidra/ILSpy và Unity Editor cần thiết không có sẵn. Báo cáo giữ rõ các phần chưa xác minh, không suy diễn parity.
- Chưa chạy kiểm thử tích hợp với game Unity thực tế hoặc benchmark hiệu năng.
- DPAPI hiện ràng buộc vào Windows user/máy; chuyển vault sang máy/user khác cần quy trình khôi phục riêng.
