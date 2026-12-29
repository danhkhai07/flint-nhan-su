# Flint Nhân sự

Module nhân sự cho cửa hàng và xưởng: **lịch ca, chấm công trên điện thoại, nghỉ phép, tăng ca, hoa hồng, bảng lương và phiếu lương có mã QR**. Mỗi nhân viên xem được công và lương của chính mình.

Backend **Go**, giao diện **TypeScript** (React), chia theo nghiệp vụ (**Domain-Driven Design**), cài được như ứng dụng (**PWA**).

Demo: https://flint-nhan-su.pages.dev

## Chạy

Cần Go 1.26 và Node 22 để build. Máy chủ của khách chỉ cần một file `bin/flint`, giao diện nằm sẵn bên trong.

```bash
make            # build giao diện và máy chủ, ra bin/flint
./bin/flint     # http://127.0.0.1:5240, cấu hình configs/nhan-su
make test       # test Go, kiểm tra kiểu TypeScript
make demo       # bản demo tĩnh cho Cloudflare Pages, ra web/dist-demo
deploy/release.sh   # gói cài đặt cho máy chủ của khách, ra release/
```

Cài lên máy chủ của khách, đăng nhập lần đầu, HTTPS, sao lưu, nâng cấp: xem [docs/HUONG-DAN-CAI-DAT.md](docs/HUONG-DAN-CAI-DAT.md).

| Biến môi trường | Ý nghĩa |
| --- | --- |
| `HOST`, `PORT` | Địa chỉ và cổng (mặc định 127.0.0.1, 5240) |
| `FLINT_CONFIG` | File cấu hình của khách (mặc định `configs/nhan-su/config.json`) |
| `FLINT_DB` | File SQLite (mặc định `flint.sqlite`) |
| `FLINT_TRUST_PROXY=1` | Khi chạy sau Caddy, Nginx hoặc Cloudflare Tunnel |
| `FLINT_BASE` | Đặt trang ở một đường dẫn con, ví dụ `/nhan-su` |
| `FLINT_COOKIE` | Tên cookie đăng nhập. Đặt khác nhau khi nhiều bản chạy chung một địa chỉ |
| `FLINT_BACKUPS`, `FLINT_BACKUP_KEEP` | Thư mục sao lưu và số bản giữ lại (mặc định 14). `off` để tắt |
| `FLINT_BACKUP_HOOK` | Chương trình nhận đường dẫn của mỗi bản sao lưu mới, để chép sang máy khác |
| `FLINT_BACKUP_DAILY=0` | Không tự sao lưu mỗi ngày, khi đã có lịch bên ngoài |
| `FLINT_DEMO=0` | Tắt dữ liệu mẫu |
| `FLINT_FRAME_ANCESTORS` | Các trang được nhúng ứng dụng trong iframe |

Lần đầu mở trang, nhập mã thiết lập mà máy chủ in ra để tạo tài khoản chủ. `flint help` liệt kê các lệnh sao lưu, khôi phục, đặt lại mật khẩu.

`GET /healthz` cho biết máy chủ và dữ liệu có sẵn sàng không.

## Khách mới

```bash
./bin/flint new configs/<khách> --name "Tên cửa hàng" --color "#0f766e"
FLINT_CONFIG=configs/<khách>/config.json ./bin/flint
```

Lệnh này tạo thư mục khách mới từ `configs/nhan-su` và bỏ dữ liệu của bản mẫu. Sửa tiếp trong `config.json` (cách gọi, đơn vị, tiền tố số phiếu), đặt logo và biểu tượng ứng dụng (`icon-192.png`, `icon-512.png`, `icon-maskable-512.png`) trong `configs/<khách>/public/`. Cấu hình sai thì chương trình báo lỗi ngay lúc mở.

## Một tháng đi qua phần mềm như thế nào

1. **Thêm nhân viên.** Ca làm, ngày phép, mức lương và cách tính hoa hồng đi theo hồ sơ. Gắn hồ sơ với một tài khoản thì người đó tự chấm công được.
2. **Xếp lịch ca.** Chọn một ca rồi quét lên lịch tuần, hoặc chép lịch tuần trước.
3. **Chấm công.** Nhân viên bấm vào, bấm ra trên điện thoại. Quản lý xem ai chưa đến, sửa giờ, duyệt tăng ca và đơn nghỉ.
4. **Chốt lương.** Lương theo công, tăng ca, hoa hồng, phụ cấp, thưởng, tạm ứng, bảo hiểm và thuế ra một bảng. Còn lần chấm công thiếu giờ ra hoặc đơn nghỉ chưa trả lời thì chưa chốt được.
5. **Trả lương.** Mỗi người có phiếu lương in được, kèm mã QR chuyển khoản nếu hồ sơ có tài khoản ngân hàng. Nhân viên tự xem phiếu của mình.

## Vai trò

Chủ cửa hàng, quản lý, kế toán, nhân viên. Quyền `staff` là hồ sơ, lịch ca, chấm công, nghỉ phép; `payroll` là lương và hoa hồng. Quản lý chỉ có quyền thứ nhất nên không thấy mức lương, kế toán có cả hai. Người khác chỉ thấy công, nghỉ phép và phiếu lương của chính mình. Sửa quyền và thêm vai trò ở trang Tài khoản. Máy chủ kiểm tra mọi yêu cầu; nhật ký ghi ai sửa lương, không ghi số tiền.

## Cấu hình

`config.json` là giá trị ban đầu. Những mục sửa trên trang Cấu hình được lưu trong dữ liệu và thắng file. Các khóa chính trong `hr`:

| Khóa | Ý nghĩa |
| --- | --- |
| `positions`, `teams` | Vị trí và bộ phận |
| `standardDays`, `dayHours`, `restDays` | Công chuẩn mỗi tháng (0 là mọi ngày trừ ngày nghỉ tuần), số giờ của một công, ngày nghỉ hằng tuần |
| `grace`, `overtimeFrom` | Bỏ qua bao nhiêu phút trễ, ở lại từ bao nhiêu phút mới tính là tăng ca |
| `selfPunch`, `networks` | Cho nhân viên tự chấm công, và chỉ chấm từ những địa chỉ mạng này |
| `showEarned` | Cho nhân viên xem hoa hồng trong tháng của mình |
| `holidays`, `overtimePct`, `restPct`, `holidayPct` | Ngày lễ, và tỷ lệ trả khi tăng ca, làm ngày nghỉ, làm ngày lễ |
| `socialPct`, `healthPct`, `jobPct`, `employerPct`, `insuranceCap`, `jobCap` | Tỷ lệ bảo hiểm và mức lương đóng tối đa |
| `selfRelief`, `dependentRelief`, `flatPct`, `flatFrom` | Giảm trừ bản thân, người phụ thuộc, và mức khấu trừ thuế 10% |

Khóa `layout` chọn menu: `side` bên trái, `top` nằm ngang. Đổi được ở xấp ảnh góc phải đầu mỗi trang (người có quyền Cấu hình mới thấy) hoặc ở trang Cấu hình.

## Quy tắc nghiệp vụ

- **Ca qua đêm** tính công cho ngày bắt đầu ca. Đổi giờ của một ca thì các ngày đã làm giữ giờ cũ.
- **Tăng ca** chỉ được tính khi quản lý duyệt số phút ở lại sau ca.
- **Hoa hồng** theo bậc, trên doanh số nhập tay mỗi tháng.
- **Tháng đã chốt giữ nguyên số**, dù sau đó mức lương hay cấu hình đổi. Chỉ mở lại được tháng gần nhất khi chưa trả ai.

**Cần kế toán của khách xem lại trước tháng lương đầu tiên:** tỷ lệ bảo hiểm, thuế, tăng ca và lịch nghỉ lễ trong bản mẫu là giá trị ban đầu, luật có thể đã đổi. Biểu thuế lũy tiến nằm trong `internal/hr/domain`.

Chưa có: phụ cấp làm đêm, quyết toán thuế năm, nộp tờ khai, máy chấm công vân tay.

## Cấu trúc

```
internal/kernel/            thứ mọi nghiệp vụ dùng chung: lỗi, số, chữ, mã
internal/platform/          hạ tầng: dữ liệu, đánh số, sự kiện, đường dẫn API, máy chủ web, cấu hình
internal/access/            Tài khoản, phân quyền, nhật ký
internal/hr/                Ca, chấm công, nghỉ phép, hoa hồng, lương
internal/suite/             ghép các nghiệp vụ thành một ứng dụng; máy chủ, demo và test đều bắt đầu từ đây
cmd/flint, cmd/demo         máy chủ; và cùng chương trình đó chạy trong trình duyệt
web/src/domains/<tên>/      trang và api.ts của từng nghiệp vụ, trùng tên với bên Go
web/src/products/           menu, giao diện và các trang của sản phẩm
configs/<khách>/            cấu hình, dữ liệu mẫu, logo
```

Mỗi nghiệp vụ gồm `domain/` (quy tắc thuần Go, không biết tới database hay web), `app/` (việc người dùng làm được), `sqlite/` (lưu và đọc) và `module.go` (đường dẫn API, kiểu cho TypeScript).

Quy ước:

1. **Quy tắc nằm trong `domain`.** Công của một ngày, hoa hồng và phiếu lương được tính ở đó, nên trang nào cũng ra cùng một số.
2. **Nghiệp vụ chỉ ghi bảng của mình.** Cần hỏi nghiệp vụ khác thì qua một interface trong `ports.go`. Báo cáo được đọc chéo bảng, không được ghi.
3. **Một yêu cầu là một transaction**, kể cả khi đi qua nhiều nghiệp vụ: hoặc xong hết, hoặc không có gì thay đổi.
4. **Kiểu dữ liệu viết một lần ở Go.** `make types` sinh `types.gen.ts`; đổi tên trường ở Go mà quên giao diện thì không build được.
5. **Đổi cấu trúc bảng** là thêm một bước vào cuối `Migrations`, không sửa bước cũ.
6. **Lỗi cho người dùng** dùng `kernel.Invalid(...)`; lỗi khác được ghi log và người dùng chỉ thấy câu chung.

## Demo không cần máy chủ

Demo nằm trên hosting tĩnh, nơi máy chủ Go không chạy được. `cmd/demo` biên dịch chính chương trình Go này sang WebAssembly, chạy trong trình duyệt trên SQLite; mỗi người xem có dữ liệu riêng trên máy họ. Nhờ vậy demo luôn đúng như bản bàn giao, không phải viết nghiệp vụ hai lần, và không mở thêm cổng nào ra internet. Tải lần đầu khoảng 2 MB sau khi nén.

## Chừa chỗ cho dự án lớn hơn

- Dữ liệu đứng sau interface `Store` và `Reports`: thêm bản PostgreSQL cạnh `sqlite/` là chạy được nhiều máy chủ, quy tắc nghiệp vụ không đổi. Đăng nhập, đánh số và phần báo cáo cũng cần bản PostgreSQL. Hiện chưa làm.
- Trợ lý AI có thể gọi đúng các hàm trong `app/` như người dùng, nên chịu cùng quy tắc. Hiện chưa làm.

## Giấy phép

Bảo lưu mọi quyền, xem [LICENSE](LICENSE).
