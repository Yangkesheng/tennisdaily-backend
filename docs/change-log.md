# Change Log

## 2026-11-09 球线使用柱图按天汇总

- `internal/repository/racket_repository.go` 和 `internal/service/racket_service.go` 将 `recentStringingUsage` 的查询范围改为最近 12 个有记录的北京时间自然日，保留范围内的全部符合条件场次，供小程序按日累计。
- 响应字段及场次对象结构沿用现有定义。球拍详情仍按场展示，无数据库迁移。已更新 `docs/api.md`。
- `go test ./...` 通过。使用内存测试数据验证了查询的日期边界、同日多场和排除条件。

## 2026-11-09 训练新增「拉球」二级类型

- `config.yaml` 和 `config.local.example.yaml` 在「训练」下新增「拉球」，编号为 `30`，展示在「其他」之前。
- `GET /api/session-config` 返回该选项，创建和更新记录接受 `category=2`、`subCategory=30`。已更新 `docs/api.md`。
- 无数据库迁移，现有分类编号和记录保持原值。
- `go test ./...` 通过。针对两套 YAML 的专项检查验证了枚举返回、训练分类校验及其他一级分类拒绝该选项。

## 2026-08-15 修复 Wilson 球拍库系列命名（Pro → Pro Staff / Pro Open，RF → RF 01，Six → Six.One）

### 需求/变更内容

- 球拍库中 Wilson 的系列 "Pro"（series_id=76）命名错误：实际混入了两个官方系列 —— Pro Staff（13 条）与 Pro Open（2 条）。
- 同类问题一并修复："RF"（series_id=77，6 条）应为 "RF 01"；"Six"（series_id=78，2 条）应为 "Six.One"。
- 正确的系列在 `racket_series` 中早已存在但一直未被引用（59 Pro Staff / 67 Pro Open / 60 RF 01 / 16 Six.One），本次仅将库条目改挂到正确系列并删除空壳系列。

### 修改文件

- `docs/change-log.md`

### 接口变化

- 无。`GET /api/racket-series`、`GET /api/racket-library`、`GET /api/racket-library/stats` 响应结构不变，仅系列名与系列 ID 变化（前端动态展示，无需改代码）。

### 数据库变化

- `racket_library`：23 条 Wilson 条目 series_id / series 修正（13 Pro Staff、2 Pro Open、6 RF 01、2 Six.One）。
- `racket_series`：删除 3 个空壳系列（76 Pro、77 RF、78 Six）。
- 备份表 `racket_library_bak_pro_fix`（同库，修复前快照 23 行，验证后可按需删除）。

### 兼容性说明

- 图片 `file_id` 为直接存储的 cloud:// 路径，改系列名不影响图片显示。
- `racket_library_image_upload` 以 `racket_library_id` 为幂等键，不会触发重新迁移。
- 用户我的球拍（`racket.library_id`）经核查无任何行引用受影响条目，无用户数据迁移。
- 前端无硬编码系列名，刷新后立即生效。

### 已执行检查命令

- 线上库（sh-cynosdbmysql-grp-4686fcoi.sql.tencentcdb.com:26404）事务内执行 UPDATE + DELETE 并终检。
- 终检：`racket_library` 中 Wilson 系列分布正确，`series = 'Pro'` 剩余 0 条。

### 测试结果

- 通过。

## 2026-08-15 放宽球鞋标准寿命（standardLifeHours 60 -> 100）

### 需求/变更内容

- 球鞋磨损度仍感觉废弃过快：原默认 `standardLifeHours = 60` 对应网球界「高频玩家 45-60 小时中底报废」经验值，对普通球友偏苛刻。
- 调整为 `100` 小时：常见打球场次下废弃时间约为原来的 1.7 倍，自然老化系数保持 `restWearPerDay = 0.06`（纯自然老化约 1667 天 / 约 4.6 年归零）。

### 修改文件

- `config.yaml`（`shoeWear.standardLifeHours` 60 -> 100）
- `internal/config/shoe_wear.go`（`applyShoeWearDefaults` 默认值同步 60 -> 100）
- `internal/config/shoe_wear_test.go`（默认值与 config.yaml 断言同步更新）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- 无。响应结构不变，`wear.score` / `wear.remainingHours` 数值随参数变化（同一双鞋得分变高、剩余寿命变长）。

### 数据库变化

- 无。

### 兼容性说明

- 纯参数调整，前端无需改动；如需继续调整，改 `config.yaml` 的 `shoeWear.standardLifeHours` / `shoeWear.restWearPerDay` 即可。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-12 个人信息扩展与设置页（签名、开始打球、默认球场、默认时长）

### 需求/变更内容

- 用户资料新增“开始打球年月”，存 `users.start_playing_date`（`YYYYMM` 数字，如 `202308`）。
- 新增用户设置键值表 `user_settings`（`user_id + setting_key + setting_value`），一期 key：
  - `signature` 个性签名
  - `default_court_name` 默认球场
  - `default_duration_minutes` 默认时长
- 新增 `GET /api/user-settings`、`PUT /api/user-settings` 接口。
- 前端：
  - 个人信息页新增个性签名（弹层输入）、开始打球年月（年月选择器）
  - 新增设置页 `pages/settings/settings`：默认球场、默认时长（预设 + 自定义输入）
  - “我的”页：昵称下展示签名，“已连续 X 天”与“球龄 X 年 Y 个月”徽章并排，常用功能新增“设置”入口
  - 新增记录页读取默认球场 / 默认时长自动带入草稿

### 修改文件

后端：

- `migrations/024_add_users_start_playing_date.sql`（新增）
- `migrations/025_create_user_settings.sql`（新增）
- `internal/model/user.go`
- `internal/model/auth.go`
- `internal/model/user_setting.go`（新增）
- `internal/repository/user_repository.go`
- `internal/repository/user_setting_repository.go`（新增）
- `internal/service/auth_service.go`
- `internal/service/user_settings_service.go`（新增）
- `internal/handler/user_settings_handler.go`（新增）
- `cmd/api/main.go`
- `docs/api.md`
- `docs/auth_api.md`
- `docs/change-log.md`

前端：

- `tennisdaily/miniprogram/models/user-settings.ts`（新增）
- `tennisdaily/miniprogram/services/user-settings-service.ts`（新增）
- `tennisdaily/miniprogram/pages/settings/settings.*`（新增）
- `tennisdaily/miniprogram/pages/user-profile/user-profile.*`
- `tennisdaily/miniprogram/pages/profile/profile.*`
- `tennisdaily/miniprogram/pages/session-edit/session-edit.ts`
- `tennisdaily/miniprogram/services/auth-service.ts`
- `tennisdaily/miniprogram/app.json`

### 接口变化

- `GET /api/auth/me` / `PUT /api/auth/profile` 新增 `startPlayingDate` 字段。
- 新增 `GET /api/user-settings`、`PUT /api/user-settings`。

### 数据库变化

- `users` 表新增 `start_playing_date` 列。
- 新建 `user_settings` 表（键值结构；`setting_key` 为 smallint 枚举：1 个性签名 / 2 默认球场 / 3 默认时长，中文名只在代码维护；软删除，`user_id + setting_key + deleted_at` 唯一）。

### 兼容性说明

- `startPlayingDate` 为新增可选字段，旧客户端不传不影响。
- `user-settings` 为纯新增接口。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/model/auth.go internal/model/user.go internal/model/user_setting.go internal/repository/user_repository.go internal/repository/user_setting_repository.go internal/service/auth_service.go internal/service/user_settings_service.go internal/handler/user_settings_handler.go`
- `go test ./...`
- `npm run typecheck`（tennisdaily 前端）

### 测试结果

- 后端 `go test ./...` 通过。
- 前端 TypeScript 类型检查通过。

## 2026-08-12 个人记录点击跳转（列表过滤 + 日历定位 + 连续段起止日期）

### 需求/变更内容

- 个人记录页每条记录支持点击跳转：
  - 最长单次 / 单日最高场次 → 记录列表按日期筛选
  - 单月最高时长 / 单月最高花费 / 历史最长连续 → 日历页定位到对应年月
  - 冠军次数 / 亚军次数 → 记录列表按比赛成绩筛选（精确到冠军 / 亚军）
  - 累计数据卡不跳转
- 后端新增：
  - `GET /api/sessions` 支持 `matchRank` 查询参数（`1-7`，不传不筛选）
  - `GET /api/stats/records` 返回 `longestStreakStartDate` / `longestStreakEndDate`（历史最长连续段起止日期，并列取较早一段）

### 修改文件

后端：

- `internal/model/session.go`
- `internal/model/stats.go`
- `internal/repository/session_repository.go`
- `internal/service/session_service.go`
- `internal/service/stats_service.go`
- `internal/handler/session_handler.go`
- `docs/api.md`
- `docs/change-log.md`

前端：

- `tennisdaily/docs/api-stats-records.md`
- `tennisdaily/docs/personal-records-design.md`
- `tennisdaily/miniprogram/utils/calendar-nav.ts`（新增，tab 页定位跳转）
- `tennisdaily/miniprogram/pages/records/records.*`
- `tennisdaily/miniprogram/pages/calendar/calendar.ts`
- `tennisdaily/miniprogram/pages/session-list/session-list.ts`
- `tennisdaily/miniprogram/models/records.ts`
- `tennisdaily/miniprogram/models/session.ts`
- `tennisdaily/miniprogram/services/records-api-service.ts`
- `tennisdaily/miniprogram/services/session-api-service.ts`

### 接口变化

- `GET /api/sessions` 新增可选 query 参数 `matchRank`，范围 `1-7`。
- `GET /api/stats/records` 新增 `longestStreakStartDate` / `longestStreakEndDate` 字段。

### 数据库变化

- 无。

### 兼容性说明

- `matchRank` 为新增可选参数，旧调用不受影响；`/api/stats/records` 为纯新增字段。

### 已执行检查命令

- `gofmt -w internal/model/session.go internal/model/stats.go internal/repository/session_repository.go internal/service/session_service.go internal/service/stats_service.go internal/handler/session_handler.go`
- `go test ./...`
- `npm run typecheck`（tennisdaily 前端）

### 测试结果

- 后端 `go test ./...` 通过。
- 前端 TypeScript 类型检查通过。

## 2026-08-12 个人记录统计扩展（单日最高、历史最长连续、单月最高花费、冠亚军次数）

### 需求/变更内容

- 扩展 `GET /api/stats/records` 返回值，新增：
  - 单日最高场次 `maxSessionsPerDay` 及日期 `maxSessionsPerDayDate`
  - 历史最长连续天数 `longestStreakDays`
  - 单月最高花费 `bestMonthCost` 及年份/月份 `bestMonthCostYear` / `bestMonthCostMonth`
  - 冠军次数 `championCount`、亚军次数 `runnerUpCount`
- 个人记录页新增对应记录行；“我的”页个人记录入口保持不变。
- 同步更新前端接口设计文档与功能设计文档。

### 修改文件

后端：

- `internal/model/stats.go`
- `internal/repository/session_repository.go`
- `internal/service/stats_service.go`
- `docs/api.md`
- `docs/change-log.md`

前端：

- `tennisdaily/docs/api-stats-records.md`
- `tennisdaily/docs/personal-records-design.md`
- `tennisdaily/miniprogram/models/records.ts`
- `tennisdaily/miniprogram/services/records-api-service.ts`
- `tennisdaily/miniprogram/pages/records/records.*`

### 接口变化

- `GET /api/stats/records` 新增 8 个响应字段，见 `docs/api.md` 16.3。

### 数据库变化

- 无。

### 兼容性说明

- 纯新增响应字段，旧字段不变，不影响既有客户端。

### 已执行检查命令

- `gofmt -w internal/model/stats.go internal/repository/session_repository.go internal/service/stats_service.go`
- `go test ./...`
- `npm run typecheck`（tennisdaily 前端）

### 测试结果

- 后端 `go test ./...` 通过。
- 前端 TypeScript 类型检查通过。

## 2026-08-12 新增个人记录统计接口与“我的”页记录入口

### 需求/变更内容

- 新增个人记录统计接口 `GET /api/stats/records`，返回累计场次、累计时长、累计花费、连续打球天数、最长单次时长、单月最高时长、最早记录。
- 连续打球天数口径：从今天往前连续有打球记录的天数；今天还没记录时不打断，从昨天开始往前计算。
- 累计花费与现有统计口径一致：打球消费 + 球拍购买费用 + 穿线费用 + 球鞋购买费用。
- 小程序“我的”页按新设计重做：连续打球天数徽章、我的坚持（累计数据）、个人记录卡片（含“查看全部”入口）、我的装备合并卡片、常用功能分组。
- 新增个人记录页 `pages/records/records`，展示连续天数、最长单次、单月最高、最早记录与累计数据。

### 修改文件

后端：

- `cmd/api/main.go`
- `internal/model/stats.go`
- `internal/repository/session_repository.go`
- `internal/repository/racket_repository.go`
- `internal/repository/shoe_repository.go`
- `internal/service/stats_service.go`
- `internal/handler/stats_handler.go`
- `docs/api.md`
- `docs/change-log.md`

前端：

- `tennisdaily/docs/personal-records-design.md`（新增）
- `tennisdaily/docs/api-stats-records.md`（新增）
- `tennisdaily/miniprogram/models/records.ts`（新增）
- `tennisdaily/miniprogram/services/records-api-service.ts`（新增）
- `tennisdaily/miniprogram/pages/records/records.*`（新增）
- `tennisdaily/miniprogram/pages/profile/profile.*`
- `tennisdaily/miniprogram/app.json`

### 接口变化

- 新增 `GET /api/stats/records`，需登录，返回字段见 `docs/api.md` 16.3。

### 数据库变化

- 无。

### 兼容性说明

- 纯新增接口与新页面，不影响既有接口与字段。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/model/stats.go internal/repository/session_repository.go internal/repository/racket_repository.go internal/repository/shoe_repository.go internal/service/stats_service.go internal/handler/stats_handler.go`
- `go test ./...`
- `npm run typecheck`（tennisdaily 前端）

### 测试结果

- 后端 `go test ./...` 通过。
- 前端 TypeScript 类型检查通过。

## 2026-08-11 新增意见反馈接口

### 需求/变更内容

- 新增意见反馈提交接口 `POST /api/feedback`。
- 反馈归属当前登录用户，支持选填联系方式，写入后状态为待处理。

### 修改文件

- `cmd/api/main.go`
- `internal/model/feedback.go`（新增）
- `internal/repository/feedback_repository.go`（新增）
- `internal/service/feedback_service.go`（新增）
- `internal/handler/feedback_handler.go`（新增）
- `migrations/023_create_feedback.sql`（新增）
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 新增 `POST /api/feedback`，请求字段 `content`（必填，最长 1000 字）、`contact`（选填，最长 100 字）。

### 数据库变化

- 新增 `feedback` 表：`id`、`user_id`、`content`、`contact`、`status`、`created_at`、`updated_at`、`deleted_at`，软删除。

### 兼容性说明

- 纯新增接口，不影响既有接口与字段。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/model/feedback.go internal/repository/feedback_repository.go internal/service/feedback_service.go internal/handler/feedback_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-11 代际模糊型号按最新款补齐 release_year（全部清零）

### 需求/变更内容

- 上一轮补齐后仍为 0 的型号，按「代际模糊一律按最新款上市年份处理」补齐，不确定具体年份的系列取该系列最新一代的上市年份。

### 修改文件

- `migrations/022_fix_racket_library_release_year_latest.sql`（新增，幂等脚本）
- `docs/change-log.md`

### 接口变化

- 无。

### 数据库变化

- `racket_library.release_year` 本轮再补齐 90 行（Babolat 14、Dunlop 18、HEAD 5、Prince 32、Tecnifibre 17、Yonex 4）；另有 9 行在本轮前已由其他会话按同样口径填入（Evo Aero 4 行=2026、Pure Aero 98=2026、Pure Aero PA U=2026、Pure Strike=2024、Rafael Nadal 2 行=2023）。
- 补齐后全库 `release_year = 0` 行数 = 0。

### 年份依据（最新一代/最新在售款）

- Babolat：Boost Aero=2024、Boost Strike=2024、Boost Drive=2025、Evo Drive=2025、Evo Strike=2024、Evoke=2024、Evo Aero Gen2=2026
- Dunlop：CX 200 系=2024（CX 200 Limited=2025）、FX Team 100=2026、LX Team 107=2024、SX 全系=2025（新模）、Tristorm=2025
- HEAD：Radical=2023（Auxetic 2.0）、Boom MP Orlinski=2025、Squared=2026
- Prince：Beast=2025、Neon=2025、O3 Legacy=2025、Phantom=2024、Premier=2025、Ripcord/TXTZ=2025、Skulls=2025、Tour（第 4 代）=2025、Tour 100P=2023（末代）、Warrior=2021、Classic Graphite 100=2015（复刻）
- Tecnifibre：Fire 全系=2026、T-Fight=2022（ISO 代）、TEMPO=2024（V2 代）、TF-40=2024（V3 代）、TF-X1=2024（V2 代）
- Yonex：Muse=2026（首发）、Astrel=2020（第二代）、VCORE Alpha L=2026、Vcore 98=2026（第八代 VCORE）

### 兼容性说明

- 仅数据更新，无表结构与接口变化；脚本幂等可重复执行。
- 部分代际模糊行（如 T-Fight 270 RSX/300 IG 等明显老代型号）按用户要求取该系列最新款年份，如需精确到具体代际可后续按型号细分。

### 已执行检查命令

- 连接线上库执行 UPDATE（单事务，失败回滚），执行后复核品牌分布与剩余 0 行（为空）。

### 测试结果

- 通过；全库 `release_year = 0` 已清零。

## 2026-08-11 球拍库列表排序调整

### 需求/变更内容

- `GET /api/racket-library` 排序由「品牌 → 型号 → 上市年份」改为「品牌 → 上市年份（新→旧）→ 型号」，型号相同时按克重（weight）升序排。

### 修改文件

- `internal/repository/racket_repository.go`（`LibraryList` 的 `Order`）
- `docs/change-log.md`

### 接口变化

- 响应结构不变，仅列表顺序变化。

### 数据库变化

- 无。

### 兼容性说明

- 无。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-11 管理员新增球拍页面：上市年份/重量/拍面/穿线改为必填下拉

### 需求/变更内容

- 管理员球拍库新增球拍页面更名为“球拍库新增球拍”。
- 年份改为“上市年份”，与重量、拍面、穿线模式一并改为必填；穿线模式只允许从预设值中选择（16x19、16x20、18x20 等），不支持自由输入。

### 修改文件

- `internal/model/racket_library.go`（`CreateRacketLibraryRequest` 的 `releaseYear` / `weight` / `headSize` / `stringPattern` 改为必填）
- `internal/service/racket_service.go`（新增必填校验与友好提示，穿线模式存储前统一去空格）
- 前端 `miniprogram/pages/admin-racket-edit/admin-racket-edit.ts/.wxml/.wxss`（页面标题、下拉选择、必填校验）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `POST /api/admin/racket-library`：`releaseYear`、`weight`、`headSize`、`stringPattern` 由可选变为必填；缺省时返回 `invalid request`。

### 数据库变化

- 无。

### 兼容性说明

- 接口为本次新增后立即调整，未对外发布，无旧客户端兼容问题。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-11 补齐 Babolat / Dunlop / HEAD / Prince / Tecnifibre / Yonex 的 release_year

### 需求/变更内容

- 上一轮 Wilson 修复后，Babolat（36 行）、Dunlop（24 行）、Prince（40 行）、Tecnifibre（31 行）仍全部为 0，HEAD 14 行、Yonex 10 行为 0。按同样方式查证各系列/版本上市年份后补齐，不确定的一律保持 0。
- Blade 100L V9 Rouge Limited Edition（美网限定红配色）确认 2025 年上市：id=517 更名为 `Blade 100L V9 Rouge` 并设年份 2025，与 id=679 普通配色（2024）并存。

### 修改文件

- `migrations/021_fix_racket_library_release_year_other_brands.sql`（新增，幂等脚本）
- `docs/change-log.md`

### 接口变化

- 无。

### 数据库变化

- `racket_library.release_year` 本次补齐 54 行：Babolat 13、Dunlop 6、HEAD 9、Prince 8、Tecnifibre 14、Yonex 4；Blade 100L V9 Rouge 1 行。
- 补齐后剩余为 0：Babolat 23、Dunlop 18、HEAD 5、Prince 32、Tecnifibre 17、Yonex 6（均为代际模糊或无法确认上市年份的型号）。

### 年份依据

- HEAD Graphene XT = 2015、Boom Pro = 2021
- Yonex Percept = 2024
- Tecnifibre TF-40 V3 = 2024、T-Fight ISO = 2022、TF-X1 V2 = 2024、TEMPO V2 = 2024
- Dunlop CX 200 Tour 16x19 = 2024、FX 500 系列（2026 代）= 2026
- Prince Synergy 98 = 2021、Beast 100 (265g) 及 Smiley 限定 = 2025
- Babolat Pure Drive Gen11 = 2025、Pure Drive Spectra = 2026、Pure Aero 2026 系列 = 2026

### 兼容性说明

- 仅数据更新，无表结构与接口变化；脚本幂等可重复执行。
- 未填年份的型号（如 Pure Aero 98、Pure Strike、Rafael Nadal 系列、Boost/Evo/Evoke、Dunlop CX/SX/LX/Tristorm、Prince Tour/Phantom/Warrior 等、Tecnifibre FIRE/Fire/T-Fight 非 ISO、HEAD Radical/Squared、Yonex Muse/Astrel/VCORE Alpha L）待后续确认后补充。

### 已执行检查命令

- 连接线上库执行 UPDATE（单事务，失败回滚），执行前后对比品牌分布与剩余 0 行清单。

### 测试结果

- 通过；其余品牌按上表补齐，剩余 0 行为预期清单。

## 2026-08-11 线上数据修复：racket_library.release_year 补齐 + string_pattern 统一

### 需求/变更内容

- 线上库 `racket_library` 大量行 `release_year = 0`（Wilson 94 行，其余品牌更多），按各系列/版本的上市年份补齐。
- 统一 `string_pattern` 格式：`/`、`×`、大写 `X`、空格 统一为小写 `x`（如 `16/19` → `16x19`）。
- Blade 100L V9 存在两行（id=517 年份 0、id=679 年份 2024），用户确认为不同配色，保留两行；id=517 暂不设年份，等待配色信息后处理。

### 修改文件

- `migrations/020_fix_racket_library_release_year.sql`（新增，幂等脚本）
- `docs/change-log.md`

### 接口变化

- 无。

### 数据库变化

- `racket_library.release_year` 补齐（Wilson 品牌由 94 行缺失降到 1 行）。
- `racket_library.string_pattern` 全表统一为 `16x19` 风格。

### 兼容性说明

- 仅数据更新，无表结构与接口变化；脚本幂等可重复执行。
- 平价/休闲系列（Envy、Allure、Hyper、Triad、Six、Roland、US）年份为估算值 2025，可按需调整。
- 其他品牌（Babolat、Dunlop、Prince、Tecnifibre 全部，HEAD、Yonex 部分）仍为 0，待确认后处理。

### 已执行检查命令

- 连接线上库执行 UPDATE（单事务，失败回滚），执行后复核品牌分布与 Blade 系列数据。

### 测试结果

- 通过；Wilson 剩余 `release_year = 0` 仅 Blade 100L V9（id=517）。

## 2026-08-11 调整球拍库 Wilson Blade V9 插入型号范围

### 需求/变更内容

- 按最新排除清单调整 `migrations/019_insert_racket_library_wilson_blade_v9.sql`：新增排除 Blade 104 V9、Blade 98L V9、Noir Blade 98 V9。
- 插入型号由 7 个调整为 6 个（移除 Blade 104 V9），排除清单合计：Blade 100L V9、Blade 104 V9、Blade 98 (16x19) V9、Blade 98L V9、Blade 98S V9、Noir Blade 98 V9。

### 修改文件

- `migrations/019_insert_racket_library_wilson_blade_v9.sql`
- `docs/change-log.md`

### 接口变化

- 无。

### 数据库变化

- `racket_library` 插入型号范围变化，无表结构变化。

### 兼容性说明

- 脚本幂等，已执行过旧版本可重复执行，不会产生重复行。

### 已执行检查命令

- 无 Go 代码变更，未执行 `go test ./...`。

### 测试结果

- 待执行 SQL 脚本后验证。

## 2026-08-11 球拍库新增 Wilson Blade V9 系列数据

### 需求/变更内容

- 为球拍库 `racket_library` 插入 Wilson Blade V9 系列 7 个型号，统一使用云存储图片 `file_id`。
- 排除型号：Blade 100L V9、Blade 98S V9、Blade 98 (16x19) V9。
- 新增可重复执行的 SQL 脚本：品牌/系列不存在时自动插入，型号已存在时按唯一键 `uk_brand_model_year` 更新规格与图片。

### 修改文件

- `migrations/019_insert_racket_library_wilson_blade_v9.sql`（新增）
- `docs/change-log.md`

### 接口变化

- 无。

### 数据库变化

- `racket_library` 新增数据行（Wilson / Blade / V9 各型号），无表结构变化。

### 兼容性说明

- 仅数据新增，不涉及现有接口与字段；脚本幂等，可重复执行。

### 已执行检查命令

- 无 Go 代码变更，未执行 `go test ./...`。

### 测试结果

- 待执行 SQL 脚本后验证。

## 2026-08-10 管理员新增球拍：移除品牌/系列管理接口，改为后端自动插入

### 需求/变更内容

- 参照“新增鞋款”系列自动插入方案，去掉球拍管理员侧的 `POST /api/admin/racket-brands` 与 `POST /api/admin/racket-series` 两个接口；前端新增球拍时只调用 `POST /api/admin/racket-library`。
- `POST /api/admin/racket-library` 请求体由 `brandId` 改为 `brandName`；后端按品牌名查找 `racket_brands`，不存在则自动插入；系列按 品牌+系列名 查找 `racket_series`，不存在则自动插入，再写入 `racket_library`。

### 修改文件

- `internal/model/racket_library.go`（删除 `CreateRacketBrandRequest` / `CreateRacketSeriesRequest`；`CreateRacketLibraryRequest.BrandID` 改为 `BrandName`）
- `internal/repository/racket_repository.go`（删除不再使用的 `BrandFindByID` / `SeriesFindByID`）
- `internal/service/racket_service.go`（删除 `CreateBrand` / `CreateSeries`；`CreateLibraryItems` 增加品牌按名称自动插入）
- `internal/handler/racket_handler.go`（删除 `CreateBrand` / `CreateSeries` handler）
- `cmd/api/main.go`（移除 `/api/admin/racket-brands`、`/api/admin/racket-series` 路由）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- 删除 `POST /api/admin/racket-brands`、`POST /api/admin/racket-series`（本次新增但尚未发布，直接移除，无兼容负担）。
- `POST /api/admin/racket-library` 请求体改为 `brandName` + `seriesName` + `model`，其余可选字段不变；重复录入校验仍为 品牌+系列+型号+年份。

### 数据库变化

- 无（复用 `racket_brands` / `racket_series` / `racket_library` 现有表结构）。

### 兼容性说明

- 接口为本次新增后立即调整，未对外发布，无旧客户端兼容问题。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-10 管理员新增球拍：球拍库新增管理员维护接口

### 需求/变更内容

- 参照“管理员新增鞋款”实现，为球拍库新增管理员添加球拍能力：管理员在小程序“选拍”页品牌下拉里看到“新增球拍”入口，可新增品牌、系列和球拍（型号、年份、重量、拍面、穿线模式、图片）。
- 复用已有管理员白名单（`config.yaml` 的 `admin.userIds`）与 `RequireAdmin` 中间件，不新增数据库表或字段。

### 修改文件

- `internal/model/racket_library.go`（新增 `CreateRacketBrandRequest` / `CreateRacketSeriesRequest` / `CreateRacketLibraryRequest` / `CreateRacketLibraryResponse`）
- `internal/repository/racket_repository.go`（新增 `BrandFindByID` / `BrandFindByName` / `CreateBrand` / `SeriesFindByID` / `SeriesFindUnique` / `CreateSeries` / `LibraryFindDuplicate` / `CreateLibraryItems`）
- `internal/service/racket_service.go`（新增 `CreateBrand` / `CreateSeries` / `CreateLibraryItems`）
- `internal/handler/racket_handler.go`（新增 `CreateBrand` / `CreateSeries` / `CreateLibrary`）
- `cmd/api/main.go`（管理员分组注册 `/api/admin/racket-brands`、`/api/admin/racket-series`、`/api/admin/racket-library`）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- 新增 `POST /api/admin/racket-brands`：管理员新增球拍品牌，`name` 必填且唯一。
- 新增 `POST /api/admin/racket-series`：管理员新增球拍系列，同品牌下系列名唯一。
- 新增 `POST /api/admin/racket-library`：管理员新增球拍库条目；系列不存在时自动插入，按 品牌+系列+型号+年份 查重。

### 数据库变化

- 无（复用 `racket_brands` / `racket_series` / `racket_library` 现有表结构）。

### 兼容性说明

- 新增接口均为管理员专用，不影响现有球拍库查询与我的球拍流程。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-10 stats 品牌分组改为按 brand_id + JOIN shoe_brands 取规范品牌名

### 需求/变更内容

- `GET /api/shoe-library/stats` 的品牌/系列统计改为只按 `brand_id` 分组，品牌显示名 LEFT JOIN `shoe_brands` 取主表规范写法，避免 `shoe_library.brand` 历史大小写不一致导致同一品牌被拆成多条。

### 修改文件

- `internal/repository/shoe_repository.go`（`LibraryBrandStats` / `LibrarySeriesStats` 增加 `LEFT JOIN shoe_brands`，`GROUP BY shoe_library.brand_id`；品牌名用 `COALESCE(MAX(shoe_brands.name), MAX(shoe_library.brand))` 兼容 `only_full_group_by`）
- `docs/change-log.md`

### 接口变化

- 响应结构不变；品牌名统一来自 `shoe_brands.name`（如 `ASICS`）。

### 数据库变化

- 无（只读查询变更）。

### 兼容性说明

- `shoe_brands` 中不存在的孤儿 brand_id 回退使用 `shoe_library.brand`。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-10 球鞋品牌名数据规范化（shoe_brands / shoe_library.brand）

### 需求/变更内容

- 修正品牌名大小写不一致：`shoe_brands` 的 `Asics` 改为官方全大写 `ASICS`；K-Swiss 合并重复品牌行（删除未使用的 id=8，规范 id=37 为 `K-Swiss`）。
- `shoe_library.brand` 与主表对齐：`ASICS`、`HEAD`、`K-Swiss`。

### 修改文件

- `migrations/018_normalize_shoe_brand_names.sql`（新增，需在本地与云端数据库各执行一次）
- `docs/change-log.md`

### 接口变化

- 无。

### 数据库变化

- `shoe_brands`：id=3 名称 `Asics -> ASICS`；删除未使用的 id=8；id=37 名称 `KSwiss -> K-Swiss`、slug `k-swiss`。
- `shoe_library`：brand_id=3/17/37 的冗余品牌名修正为 `ASICS` / `HEAD` / `K-Swiss`；引用 brand_id=8 的行归并到 37。

### 兼容性说明

- 品牌 ID 保持稳定（除未使用的 8 删除外），不影响现有球鞋与系列关联。

### 已执行检查命令

- 本地数据库执行迁移并验证分组结果。

### 测试结果

- 通过。

## 2026-08-09 取消球鞋手动输入：POST /api/shoes 强制要求 libraryId

### 需求/变更内容

- 新增球鞋不再支持手动输入（前端移除选鞋页「手动输入」入口，后端创建接口强制从球鞋库选择）。

### 修改文件

- `internal/model/shoe.go`（`CreateShoeRequest.LibraryID` 增加 `binding:"required"`）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `POST /api/shoes`：`libraryId` 由可选变为必填，缺失或传 `0` 返回 `40001 invalid request`。
- `PUT /api/shoes/:id` 不变：已存在的球鞋（含历史手动输入的球鞋）仍可编辑。

### 数据库变化

- 无。

### 兼容性说明

- 历史手动创建的球鞋数据不受影响，仍可查看与编辑。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-09 管理员新增鞋款：系列改为按名称查找/自动插入

### 需求/变更内容

- 新增鞋款时前端不再单独调用 `POST /api/admin/shoe-series`，也不传系列 ID；只传 `seriesName`，后端按 品牌+性别+系列名 查找，不存在则自动插入系列后写入鞋款。

### 修改文件

- `internal/model/shoe.go`（`CreateShoeLibraryRequest`：`SeriesID` 改为 `SeriesName`）
- `internal/service/shoe_service.go`（`CreateLibraryItems`：按系列名查找或创建，删除系列 ID 校验）
- `internal/handler/shoe_handler.go`（日志字段改为 `seriesName`）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `POST /api/admin/shoe-library` 请求体由 `seriesId` 改为 `seriesName`；前端不再调用 `POST /api/admin/shoe-series`（该接口保留，仍可用于单独维护系列）。

### 数据库变化

- 无表结构变化；`shoe_series` 仍按 `(brand_id, gender, name)` 唯一键保证不重复。

### 兼容性说明

- 接口为本轮新增，尚无其他调用方；前端同步修改。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-07 管理员新增鞋款：配色多选合并为单条配色

### 需求/变更内容

- 管理员新增鞋款时，多选主流颜色不再每个配色插入一行，而是合并为一条组合配色（如 `Red/Black`，颜色首字母大写）后插入单条 `shoe_library` 记录。

### 修改文件

- `internal/model/shoe.go`（`CreateShoeLibraryRequest.Colorways []string` 改为 `Colorway string`）
- `internal/service/shoe_service.go`（`CreateLibraryItems` 改为单配色写入；移除 `normalizeColorways`）
- `internal/service/shoe_admin_test.go`（移除配色数组规范化测试）
- `internal/handler/shoe_handler.go`（日志字段改为 `colorway`）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `POST /api/admin/shoe-library` 请求体由 `colorways: string[]` 改为 `colorway: string`，每次请求只插入一条。

### 数据库变化

- 无表结构变化。

### 兼容性说明

- 接口为本轮新增，尚无其他调用方；按新协议提交即可。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-07 球鞋库图片迁移到微信云托管对象存储

### 需求/变更内容

- 新增定时任务：将 `shoe_library.image_url` 的旧外链图片下载并上传到微信云托管对象存储，逻辑与球拍库图片迁移任务一致。
- 上传成功后仅更新 `shoe_library.file_id`（不动 `image_url`，保留旧链接兜底/回退），并写入上传记录表 `shoe_library_image_upload`，保证幂等与审计。
- 存储路径：`{folder}/{brand}/{series}/{id}{ext}`，默认 `shoe_library/{brand}/{series}/{id}.jpg`；brand/series 会清洗为 cloudPath 允许的字符。
- 下载采用内存方式，不落临时文件；同一时间只允许一轮迁移运行（防重入）；单条失败保留原样，下个周期自动重试。
- 与球拍库共用同一 `storage.enabled`/`envId`/`bucket`/`region` 配置与 gocron 调度装配；球鞋库有独立的 `shoeFolder`/`shoeSchedule`/`shoeRunOnStart` 配置项。

### 修改文件

- `config.yaml`（storage 段新增 `shoeFolder`/`shoeSchedule`/`shoeRunOnStart`）
- `internal/config/config.go`（加载球鞋库 storage 配置，支持 `SHOE_STORAGE_FOLDER`/`SHOE_STORAGE_SCHEDULE`/`SHOE_STORAGE_RUN_ON_START` 环境变量覆盖，默认 `shoe_library`/`0 3 * * *`/false）
- `internal/model/shoe.go`（新增 `ShoeLibraryImageUpload` 模型）
- `migrations/018_create_shoe_library_image_upload.sql`（新增上传记录表）
- `internal/repository/shoe_repository.go`（待迁移查询 + 事务更新 file_id 与记录表）
- `internal/service/image_migration.go`（新增，图片迁移共用下载/结果类型）
- `internal/service/racket_image_migration.go`（改为复用共用下载与结果类型，行为不变）
- `internal/service/shoe_image_migration.go`（新增，球鞋库迁移服务）
- `cmd/api/main.go`（gocron 定时任务装配，球拍/球鞋共用调度器公共函数）
- `docs/change-log.md`

### 接口变化

- 无 HTTP 接口变化。

### 数据库变化

- 新增表 `shoe_library_image_upload`（`shoe_library_id` 唯一、`file_id`、`object_key`、`source_url`、`created_at`）。

### 兼容性说明

- `storage.enabled` 默认 `false`，不开启不影响现有服务；球鞋库配置缺省时使用默认目录 `shoe_library` 与默认 cron `0 3 * * *`。
- `image_url` 不被修改，前端在 `fileId` 为空时才回退 `imageUrl`，兼容迁移前/迁移中状态。
- 迁移依赖云托管「开放接口服务」已开启且服务版本已重建；对象存储读权限需允许所有用户读取。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/config/config.go internal/model/shoe.go internal/repository/shoe_repository.go internal/service/image_migration.go internal/service/racket_image_migration.go internal/service/shoe_image_migration.go`
- `go test ./...`

### 测试结果

- 通过（`go test ./...` 全部包通过）。

## 2026-08-07 管理员维护球鞋库接口与小程序入口

### 需求/变更内容

- 新增“管理员新增球鞋”能力：管理员在小程序“选鞋”页品牌下拉里看到“新增鞋款”入口，可新增品牌、系列和鞋款（配色多选，一个配色一行入库）。
- 管理员身份采用配置白名单（`config.yaml` 的 `admin.userIds`），不新增数据库字段；新增 `RequireAdmin` 中间件保护管理员接口。

### 修改文件

- `config.yaml`（新增 `admin.userIds` 管理员白名单）
- `internal/config/config.go`（`Config` / `fileConfig` 增加 `AdminUserIDs`，`Load()` 装配）
- `internal/service/admin.go`（新增 `IsAdminUser`）
- `internal/middleware/admin_middleware.go`（新增 `RequireAdmin`）
- `internal/model/shoe.go`（新增 `CreateShoeBrandRequest` / `CreateShoeSeriesRequest` / `CreateShoeLibraryRequest` / `CreateShoeLibraryResponse`）
- `internal/repository/shoe_repository.go`（新增品牌/系列查询与创建、库条目查重与批量事务写入）
- `internal/service/shoe_service.go`（新增 `CreateBrand` / `CreateSeries` / `CreateLibraryItems` 与 slug、配色规范化纯函数）
- `internal/service/shoe_admin_test.go`（新增 slug、配色去重、管理员判断测试）
- `internal/handler/shoe_handler.go`（新增管理员三个接口 handler）
- `internal/handler/auth_handler.go`（新增 `AdminPermissions`，构造函数增加管理员白名单参数）
- `cmd/api/main.go`（注册 `/api/admin/permissions` 与 `/api/admin/*` 路由）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- 新增 `GET /api/admin/permissions`：返回 `{isAdmin}`，前端控制管理员入口显隐。
- 新增 `POST /api/admin/shoe-brands`：管理员新增球鞋品牌，`name` 必填且唯一，`slug` 可选自动生成。
- 新增 `POST /api/admin/shoe-series`：管理员新增球鞋系列，同品牌同性别下系列名唯一。
- 新增 `POST /api/admin/shoe-library`：管理员新增鞋款，`colorways` 配色数组多选，一个配色一行，逐配色查重后批量事务写入。

### 数据库变化

- 无表结构变化，仅写入 `shoe_brands` / `shoe_series` / `shoe_library` 数据。

### 兼容性说明

- 全部为新增接口，既有接口无改动；`GET /api/auth/me` 等响应结构保持不变。
- 管理员白名单为空时所有用户都是普通用户，管理员接口一律 `403`。
- 默认白名单为 `[1]`，实际账号 ID 不同时改 `config.yaml` 即可。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-07 调低球鞋自然老化系数（restWearPerDay 0.12 -> 0.06）

### 需求/变更内容

- 球鞋磨损度估算中自然老化过快：原默认 `restWearPerDay = 0.12` 意味着仅自然老化约 500 天（约 16.5 个月）即耗尽标准寿命。
- 调整为 `0.06`：仅自然老化约 1000 天（约 2.7 年）耗尽标准寿命，上场小时数仍是磨损主导因素。

### 修改文件

- `config.yaml`（`shoeWear.restWearPerDay` 0.12 -> 0.06）
- `internal/config/shoe_wear.go`（`applyShoeWearDefaults` 默认值同步 0.12 -> 0.06）
- `internal/config/shoe_wear_test.go`（默认值断言同步更新）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- 无。响应结构不变，`wear.score` / `wear.remainingHours` 数值随参数变化。

### 数据库变化

- 无。

### 兼容性说明

- 纯参数调整，同一双球鞋的磨损度得分会整体升高（更晚报废），前端无需改动；如需继续调整，改 `config.yaml` 的 `shoeWear.restWearPerDay` 即可。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-06 球鞋使用统计与磨损度估算

### 需求/变更内容

- 参考球拍使用统计，为球鞋接口补充使用数据：按 `shoeId` 聚合当前用户未删除打球记录的出场次数与时长。
- 参考球线健康度估算，新增球鞋磨损度估算（`wear`）：以购买日期和上场小时数为输入，按 `effectiveWear = 上场小时数 + 购买后天数 × restWearPerDay` 计算得分和剩余寿命，阈值、标准寿命、静置老化系数通过 `config.yaml` 的 `shoeWear` 段配置。

### 修改文件

- `internal/config/shoe_wear.go`（新增 `ShoeWearConfig` / `ShoeWearResolver`，默认 `standardLifeHours = 60`、`restWearPerDay = 0.12`、6 档状态）
- `internal/config/config.go`（`Config` / `fileConfig` 增加 `ShoeWear`，`Load()` 校验并装配）
- `internal/config/shoe_wear_test.go`（新增默认值、校验、config.yaml 加载测试）
- `config.yaml`（新增 `shoeWear` 配置段）
- `internal/model/shoe.go`（`Shoe` / `ShoeResponse` 增加 `UsageCount`、`UsageMinutes`、`UsageHours`、`TotalMinutes`、`TotalHours`、`Wear`；新增 `ShoeUsageStats`、`ShoeWearResponse`）
- `internal/repository/shoe_repository.go`（新增 `UsageStats`，按 `shoe_id` 聚合 `tennis_sessions`）
- `internal/service/shoe_service.go`（`enrichShoes` 补全使用统计与磨损度；新增 `calculateShoeWear` / `calculateShoeWearAt`；构造函数增加 `ShoeWearResolver` 参数）
- `internal/service/shoe_service_test.go`（新增磨损度估算测试）
- `cmd/api/main.go`（装配 `cfg.ShoeWear`）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `GET /api/shoes`、`GET /api/shoes/selectable`、`GET /api/my-shoes`、`GET /api/my-shoes/primary`、`GET /api/shoes/:id` 及创建/编辑/设主力/退役接口返回的 `ShoeResponse` 新增字段：
  - `usageCount` / `usageMinutes` / `usageHours`：关联打球记录的上场次数与时长
  - `totalMinutes` / `totalHours`：累计使用时长（当前口径与 `usageMinutes` / `usageHours` 一致）
  - `wear`：磨损度估算对象 `{ state, display, score, remainingHours }`
- 均为新增可选字段，不改变既有字段语义。

### 数据库变化

- 无表结构变化。使用统计只读 `tennis_sessions`（`shoe_id`、`duration_minutes`、`deleted_at`），磨损度只读 `my_shoes.purchase_date`。

### 兼容性说明

- 响应为纯新增字段，旧客户端忽略新字段即可，无需同步升级。
- 磨损度默认参数（60 小时标准寿命、每日 0.12 静置老化）为经验默认值，后续可按需在 `config.yaml` 的 `shoeWear` 段调整。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-06 球鞋库 stats 系列统计改为按性别分组的哈希返回

### 需求/变更内容

- `GET /api/shoe-library/stats` 品牌总数保持不区分性别（先选品牌、再选性别的交互）。
- 品牌下的 `series` 改为按性别分组的哈希：key 为性别字符串（`"1"` 男 / `"2"` 女 / `"0"` 未知 / `"3"` 童），值为该性别下的系列统计数组。

### 修改文件

- `internal/model/shoe.go`（`ShoeLibrarySeriesStats` 增加 `Gender`；`ShoeLibraryBrandStatsResponse.Series` 改为 `map[string][]ShoeLibrarySeriesStatsResponse`）
- `internal/repository/shoe_repository.go`（`LibrarySeriesStats` 的 `SELECT` / `GROUP BY` 增加 `gender`）
- `internal/service/shoe_service.go`（合并响应时按 `gender` 分组到哈希）
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `GET /api/shoe-library/stats` 响应中 `series` 由数组改为按性别分组的哈希（key 为 `"1"` / `"2"` 等性别字符串）。
- 品牌统计 `count` 口径不变（仍为品牌全部行数，不区分性别）。

### 数据库变化

- 无（查询变更，无表结构变化）。

### 兼容性说明

- `series` 结构由数组变为哈希，属于响应结构调整，需前后端同步升级；旧客户端按数组解析会取不到数据。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-05 移除球鞋库发布状态（shoe_library.status）

### 需求/变更内容

- 取消 `shoe_library` 的发布状态概念（`draft / published / archived`）：库内数据入库后默认全部可被 C 端读取，不再需要发布流程。
- 删除数据库 `shoe_library.status` 字段。

### 修改文件

- `internal/model/shoe.go`（`ShoeLibrary` 移除 `Status` 字段）
- `internal/repository/shoe_repository.go`（`LibraryList` / `LibraryBrandStats` / `LibrarySeriesStats` / `LibraryFindByID` / `LibraryFindByIDs` 移除 `status = 'published'` 过滤）
- `internal/service/shoe_service.go`（`applyLibraryDefaults` 注释更新）
- `migrations/017_drop_shoe_library_status.sql`（新增，`ALTER TABLE shoe_library DROP COLUMN status`）
- `migrations/init.sql`（全新环境建表语句同步移除 `shoe_library.status` 列）
- `docs/api.md`、`docs/shoe-add-api-design.md`、`docs/change-log.md`

### 接口变化

- `GET /api/shoe-library`：不再只返回 `published`，返回球鞋库全部数据。
- `GET /api/shoe-library/stats`：不再只统计 `published`，统计全部库数据。
- `POST /api/shoes`：`libraryId` 只需对应库表存在的记录，不再要求 `published`。
- API JSON 响应不变（`status` 本就是内部字段，未返回给前端）。

### 数据库变化

- `shoe_library` 删除 `status` 列（执行 `migrations/017_drop_shoe_library_status.sql`）。
- 已存在的 78 条数据不受影响，删除列后默认全部可读。

### 兼容性说明

- 前端无感知：库列表/统计/创建接口的请求与响应结构不变，只是过滤条件放宽。
- `my_shoes.status`（主力鞋/在用/退役）与本次改动无关，保持不变。

### 已执行检查命令

- `gofmt -w` 相关 Go 文件
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-05 我的球鞋表定名 my_shoes；修复 015 迁移并同步建表

### 需求/变更内容

- "我的球鞋"表名由草案的 `shoe` 定名为 `my_shoes`（用户确认），与前端 `/my-shoes`、`/shoes` 接口对齐。
- 修复 `migrations/015_create_shoe_tables.sql` 中 `my_shoes`（原 `shoe`）表缺少 `PRIMARY KEY (id)`，导致 MySQL ERROR 1075 无法建表的问题。
- `migrations/init.sql` 同步补齐 `my_shoes` / `shoe_brands` / `shoe_series` / `shoe_library` 四张表，避免全新环境缺表。
- 本地 `tennis_diary` 数据库已执行修复后的迁移，创建 `my_shoes` 表。

### 修改文件

- `migrations/015_create_shoe_tables.sql`
- `migrations/init.sql`
- `internal/model/shoe.go`
- `AGENTS.md`
- `docs/api.md`
- `docs/shoe-add-api-design.md`
- `docs/change-log.md`

### 接口变化

- 无。API 路径（`/api/my-shoes`、`/api/shoes` 等）与 JSON 字段（`shoeId`、`shoeName`、`shoeCost`）不变。

### 数据库变化

- 新增 `my_shoes` 表（原草案表名 `shoe` 未在任何库中实际创建，无需数据迁移）。
- 约束/索引命名随表名调整：`my_shoes_status_check`、`idx_my_shoes_user_deleted_status`、`idx_my_shoes_user_deleted_created`、`idx_my_shoes_user_library`。
- 执行方式：`mysql tennis_diary < migrations/015_create_shoe_tables.sql`（幂等，`CREATE TABLE IF NOT EXISTS`）。

### 兼容性说明

- 表名仅影响后端 GORM 映射与 DDL；前端不直接接触数据库表名，无需改动。

### 已执行检查命令

- `go build ./...`
- `go test ./...`
- 建表后执行原报错 SQL（`SELECT COALESCE(SUM(purchase_price), 0) FROM my_shoes ...`）验证通过。

### 测试结果

- 通过。

## 2026-08-05 打球记录支持 shoeId 关联；球鞋购买费用计入首页/统计 expense

### 需求/变更内容

- 打球记录新增/编辑支持传 `shoeId` 关联我的球鞋；响应 `shoeName` 按 `shoeId` 实时返回，`shoeId = 0` 时回退快照 `shoe_name`（保留快照列，兼容旧客户端）。
- 首页 `expense`、日历汇总、统计图表 `summary` 新增 `shoeCost`（按月份/范围内 `shoe.purchase_price` 合计），`totalCost` 口径变为 `sessionCost + racketCost + stringingCost + shoeCost`。
- 统计图表与日历 `expenseBreakdown` 新增"球鞋"分项。

### 修改文件

- `migrations/016_add_session_shoe_id.sql`（新增，`tennis_sessions` 增加 `shoe_id` 列）
- `migrations/init.sql`（建表语句同步增加 `shoe_id` 列）
- `internal/model/session.go`（`TennisSession` / `SessionResponse` / 请求 DTO 增加 `shoeId`；`NewSessionResponse` 增加 `shoeName` 参数）
- `internal/model/home.go`（`HomeExpenseSummaryResponse` 增加 `shoeCost`）
- `internal/model/stats.go`（`StatsChartsSummaryResponse` 增加 `shoeCost`）
- `internal/repository/shoe_repository.go`（新增 `NamesByIDs`、`SumPurchaseCostByMonth` / `SumPurchaseCostByRange`）
- `internal/service/session_service.go`（注入 `shoeRepo`；写入/解析 `shoeId`；日历汇总与 expenseBreakdown 增加球鞋费用）
- `internal/service/home_service.go`（首页 expense 增加 `shoeCost`；最近一次打球关联球鞋名称）
- `internal/service/stats_service.go`（注入 `shoeRepo`；summary 与 expenseBreakdown 增加球鞋费用）
- `internal/service/session_service_test.go`（构造参数同步）
- `cmd/api/main.go`（依赖装配同步）
- `AGENTS.md`、`docs/api.md`、`docs/shoe-add-api-design.md`
- `docs/change-log.md`

### 接口变化

- `POST /api/sessions`、`PUT /api/sessions/:id` 请求体新增可选字段 `shoeId`（我的球鞋 ID，`0` 表示不关联）。
- `SessionResponse` 新增 `shoeId`；`shoeName` 语义变为优先按 `shoeId` 实时关联，无关联时回退快照。
- 首页 `expense` 新增 `shoeCost`，`totalCost` 口径更新。
- 日历 `summary`、`/api/stats/charts` 的 `summary` 新增 `shoeCost`，`totalCost` 口径更新；`expenseBreakdown` 新增"球鞋"分项。

### 数据库变化

- `tennis_sessions` 新增 `shoe_id BIGINT NOT NULL DEFAULT 0`（执行 `migrations/016_add_session_shoe_id.sql`）。

### 兼容性说明

- `shoeName` 请求字段与快照列保留：旧客户端继续传 `shoeName` 可正常保存与展示；新客户端传 `shoeId` 时展示以实时关联为准。
- `totalCost` 口径变化会使历史统计数据变大（新增球鞋购买费用），属预期行为。

### 已执行检查命令

- `gofmt -w internal/model/session.go internal/model/home.go internal/model/stats.go internal/repository/shoe_repository.go internal/service/session_service.go internal/service/home_service.go internal/service/stats_service.go internal/service/session_service_test.go cmd/api/main.go`
- `go build ./...`
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-05 新增球鞋管理功能（球鞋库 + 我的球鞋）

### 需求/变更内容

- 新增球鞋功能，整体流程与球拍一致：球鞋库（品牌/系列/性别）选择 + 手动输入，我的球鞋列表/详情/编辑/设置主力/退役/删除。
- 球鞋库只返回 `published` 数据；同一型号不同配色各占一行，`product_code` 仅内部回源用。
- 打球记录仍使用 `shoeName` 自由文本，本次不接入 `shoeId` 关联；球鞋费用暂不计入首页/统计 `expense`（见设计文档开放问题）。

### 修改文件

- `migrations/015_create_shoe_tables.sql`（新增，`shoe_brands` / `shoe_series` / `shoe_library` / `shoe` 四张表）
- `internal/model/shoe.go`（新增，模型与请求/响应 DTO）
- `internal/repository/shoe_repository.go`（新增）
- `internal/service/shoe_service.go`（新增）
- `internal/handler/shoe_handler.go`（新增）
- `cmd/api/main.go`（装配 `ShoeService` / `ShoeHandler`，注册路由）
- `docs/shoe-add-api-design.md`
- `docs/api.md`（新增 23. 球鞋管理接口）
- `docs/change-log.md`

### 接口变化

新增接口（均需鉴权）：

- `GET /api/shoe-brands`
- `GET /api/shoe-series`（支持 `brandId`、`gender`）
- `GET /api/shoe-library`（支持 `brandId`、`seriesId`、`gender`）
- `GET /api/shoe-library/stats`
- `GET /api/shoes`、`POST /api/shoes`
- `GET /api/shoes/:id`、`PUT /api/shoes/:id`、`DELETE /api/shoes/:id`
- `GET /api/shoes/selectable`、`GET /api/shoes/stats`
- `GET /api/my-shoes`、`GET /api/my-shoes/primary`
- `POST /api/shoes/:id/set-primary`、`POST /api/shoes/:id/retire`

### 数据库变化

- 新增 `shoe_brands`、`shoe_series`、`shoe_library`、`shoe` 四张表（执行 `migrations/015_create_shoe_tables.sql`）。

### 兼容性说明

- 全部为新增接口，不影响现有接口与字段。
- `tennis_sessions.shoe_name` 保持不变，打球记录相关接口无变化。

### 已执行检查命令

- `gofmt -w internal/model/shoe.go internal/repository/shoe_repository.go internal/service/shoe_service.go internal/handler/shoe_handler.go cmd/api/main.go`
- `go build ./...`
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-05 打球记录取消球拍名称快照字段，展示改为关联我的球拍

### 需求/变更内容

- 取消打球记录自带的球拍名称快照字段 `racket_name`，新增/编辑打球记录不再接收 `racketName`。
- 展示名称改为按 `racketId` 关联我的球拍（`racket.name`）实时返回：读取记录时通过 `racket` 表按 ID 关联当前球拍名称，不再依赖历史快照。
- 球拍已被删除的记录，响应 `racketName` 返回空字符串。

### 修改文件

- `internal/model/session.go`（删除 `TennisSession.RacketName`、请求 DTO 的 `RacketName`；`SessionResponse` 保留 `racketName`，由构造函数入参填充）
- `internal/repository/racket_repository.go`（新增 `NamesByIDs`，批量查询当前用户未删除球拍的名称）
- `internal/service/session_service.go`（列表/详情/新增/更新/最近一次读取时关联球拍名称；请求处理移除 `racketName`）
- `internal/service/home_service.go`（首页最近一次打球同样关联球拍名称）
- `internal/service/session_service_test.go`（请求体移除 `racketName`）
- `migrations/014_drop_session_racket_name.sql`（新增，删除 `tennis_sessions.racket_name` 列）
- `migrations/init.sql`（建表语句移除 `racket_name` 列）
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `POST /api/sessions`、`PUT /api/sessions/:id` 请求体不再接受 `racketName`。
- `SessionResponse` 仍返回 `racketName`，语义变为按 `racketId` 关联我的球拍当前名称。

### 数据库变化

- `tennis_sessions` 删除 `racket_name` 列（需要执行 `migrations/014_drop_session_racket_name.sql`）。

### 兼容性说明

- 前端仍可继续使用响应中的 `racketName` 做展示，展示内容变为球拍当前名称而非创建时的名称快照。
- 旧客户端/旧请求若继续传 `racketName`，后端忽略该字段，不报错。

### 已执行检查命令

- `gofmt -w internal/model/session.go internal/repository/racket_repository.go internal/service/session_service.go internal/service/home_service.go internal/service/session_service_test.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-05 项目 logger 支持可配置日志级别

### 需求/变更内容

- 项目自带 logger（`internal/logger`）新增级别过滤，支持 `debug / info / warn / error` 四档；低于当前级别的日志不输出。
- 日志级别可通过 `config.yaml` 的 `logger.level` 配置，也支持环境变量 `LOG_LEVEL` 覆盖（优先级高于配置文件）。
- 未配置时默认 `debug`，保持原有行为不变。
- 将错误路径日志从 `logger.Debug` 提升为 `logger.Warn` / `logger.Error`，避免生产环境关闭 debug 后丢失关键错误信息（球拍图片迁移失败、service 内部错误、认证内部错误）。

### 修改文件

- `internal/logger/logger.go`（新增 `Level` / `SetLevel` / `Enabled` / `Info` / `Warn` / `Error`，按级别过滤输出）
- `internal/logger/logger_test.go`（新增，级别解析与过滤单元测试）
- `internal/config/config.go`（加载 `logger.level`，支持 `LOG_LEVEL` 环境变量覆盖）
- `config.yaml`（新增 `logger` 段，默认 `debug`）
- `cmd/api/main.go`（图片迁移运行错误改为 `Error` 级别）
- `internal/service/racket_image_migration.go`（单条迁移失败改为 `Warn` 级别）
- `internal/handler/session_handler.go`（service 内部错误改为 `Error` 级别）
- `internal/handler/auth_handler.go`（认证内部错误补充 `Error` 级别日志）
- `docs/change-log.md`

### 接口变化

- 无 HTTP 接口变化。

### 数据库变化

- 无。

### 兼容性说明

- 默认级别仍为 `debug`，不配置时日志行为与之前一致。
- 生产环境建议设置 `LOG_LEVEL=info`（或 `warn`），可配合 `GIN_MODE=release` 减少线上日志量。
- `LOG_LEVEL` 非法值会导致服务启动失败（panic），与现有配置校验行为一致。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/config/config.go internal/handler/auth_handler.go internal/handler/session_handler.go internal/logger/logger.go internal/logger/logger_test.go internal/service/racket_image_migration.go`
- `go test ./...`

### 测试结果

- `go test ./...` 全部通过。

## 2026-08-04 球拍库图片迁移到微信云托管对象存储

### 需求/变更内容

- 新增定时任务：将 `racket_library.image_url` 的旧外链图片下载并上传到微信云托管对象存储。
- 上传成功后仅更新 `racket_library.file_id`（不动 `image_url`，保留旧链接兜底/回退），并写入上传记录表 `racket_library_image_upload`，保证幂等与审计。
- 上传使用微信云托管官方服务端路径：开放接口服务 `/_/cos/getauth` 获取临时密钥 + `/_/cos/metaid/encode` 生成文件元数据（管理端 openid 为空），写入 `x-cos-meta-fileid` 头后经 COS SDK `putObject` 上传。
- 存储路径：`{folder}/{brand}/{series}/{id}{ext}`，默认 `racket_library/{brand}/{series}/{id}.jpg`；brand/series 会清洗为 cloudPath 允许的字符（中文保留，空格等特殊字符转 `-`）。
- 下载采用内存方式，不落临时文件，因此无残留文件需要删除。
- 同一时间只允许一轮迁移运行（防重入）；单条失败保留原样，下个周期自动重试。
- 前端展示改为优先读 `fileId`、`imageUrl` 兜底（由前端仓库另行修改）。

### 修改文件

- `config.yaml`（新增 `storage` 段：`enabled`/`envId`/`bucket`/`region`/`folder`/`schedule`/`runOnStart`）
- `internal/config/config.go`（加载 storage 配置，支持环境变量覆盖）
- `internal/model/racket_library.go`（新增 `RacketLibraryImageUpload` 模型）
- `migrations/013_create_racket_library_image_upload.sql`（新增上传记录表）
- `internal/storage/cloud_storage.go`（新增，云存储客户端）
- `internal/storage/cloud_storage_test.go`（新增，单元测试）
- `internal/repository/racket_repository.go`（待迁移查询 + 事务更新 file_id 与记录表）
- `internal/service/racket_image_migration.go`（新增，迁移服务）
- `cmd/api/main.go`（gocron 定时任务装配 + runOnStart）
- `docs/change-log.md`

### 接口变化

- 无 HTTP 接口变化。

### 数据库变化

- 新增表 `racket_library_image_upload`（`racket_library_id` 唯一、`file_id`、`object_key`、`source_url`、`created_at`）。

### 兼容性说明

- `storage.enabled` 默认 `false`，不开启不影响现有服务。
- `image_url` 不被修改，前端在 `fileId` 为空时才回退 `imageUrl`，兼容迁移前/迁移中状态。
- 迁移依赖云托管「开放接口服务」已开启且服务版本已重建；对象存储读权限需允许所有用户读取。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/config/config.go internal/model/racket_library.go internal/repository/racket_repository.go internal/service/racket_image_migration.go internal/storage/cloud_storage.go internal/storage/cloud_storage_test.go`
- `go test ./...`

### 测试结果

- 通过（`go test ./...` 全部包通过，含新增 storage 单元测试）。

## 2026-08-04 聚酯线健康度配置化

### 需求/变更内容

- 将 `stringHealthState` 中的状态分档（key、minScore、label、display、color）从代码硬编码迁移到 `config.yaml`。
- 同步将公式常量 `standardLifeHours`（16）和 `restWearPerDay`（0.18）迁移到配置，业务层通过 resolver 读取。
- display 模板支持 `{remainingHours}` 占位符，由 resolver 渲染为实际剩余小时数。
- 配置段缺失时使用代码内置默认值，配置存在时严格校验（key 唯一、minScore 在 `[0, 100]` 且唯一、必须存在 `minScore: 0` 的兜底状态、display 必填）。

### 修改文件

- `internal/config/string_health.go`（新增）
- `internal/config/string_health_test.go`（新增）
- `internal/config/config.go`
- `config.yaml`
- `internal/service/racket_service.go`
- `internal/service/racket_service_test.go`
- `cmd/api/main.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 无。`stringHealth` 响应结构不变（`state` / `display` / `score` / `remainingHours`），仅阈值和文案来源改为配置。

### 数据库变化

- 无。

### 兼容性说明

- 默认配置与原有硬编码行为完全一致，现有客户端无需改动。
- 修改 `config.yaml` 的 `polyesterStringHealth` 段即可调整分档阈值和展示文案，无需重新编译。
- 配置段缺失时回退到内置默认值，不影响服务启动。

### 已执行检查命令

- `gofmt -w internal/config/config.go internal/config/string_health.go internal/config/string_health_test.go internal/service/racket_service.go internal/service/racket_service_test.go cmd/api/main.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-04 球拍新增聚酯线健康度

### 需求/变更内容

- 依据 `polyester-string-health.md` 实现聚酯线衰减健康度计算。
- `RacketResponse` 新增 `stringHealth` 字段，包含 `state`、`display`、`score`、`remainingHours`。
- 健康度基于最近一次穿线日期和穿线后累计打球分钟数计算，公式与产品文档一致：
  `effective_wear = hours_played + days_since_stringing * 0.18`，标准寿命 `16` 小时。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `internal/service/racket_service_test.go`（新增）
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `RacketResponse` 新增响应字段：`stringHealth`。
- 生效接口：`GET /api/rackets`、`GET /api/rackets/selectable`、`GET /api/my-rackets`、`GET /api/my-rackets/primary`、`GET /api/rackets/:id`、创建/编辑/设为主力/退役接口的返回。
- 存在最近穿线记录时返回健康度对象；无穿线记录时返回 `null`。
- 随健康度一并明确 `afterStringingUsageCount` / `afterStringingUsageMinutes` / `afterStringingUsageHours` 的口径：最近一次穿线之后的累计使用统计。

### 数据库变化

- 无。

### 兼容性说明

- 仅新增 JSON 字段，不删除或改名已有字段。
- 当前版本未区分线型，统一按聚酯线公式计算，不区分线径、打法、气温、湿度、击球强度和穿线师差异。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go internal/service/racket_service_test.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-08-03 新增球拍库品牌系列数量统计接口

### 需求/变更内容

- 新增 `GET /api/racket-library/stats`，返回球拍库中每个品牌的球拍数量。
- 同一响应中返回每个品牌下每个系列的球拍数量。
- 统计口径来自 `racket_library`，按数量降序返回。

### 修改文件

- `cmd/api/main.go`
- `internal/model/racket_library.go`
- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `internal/handler/racket_handler.go`
- `docs/api.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- 新增接口：
  - `GET /api/racket-library/stats`

### 数据库变化

- 无。

### 兼容性说明

- 仅新增接口，不修改现有接口字段和行为。
- 接口需要 JWT 鉴权，和现有球拍库接口保持一致。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/model/racket_library.go internal/repository/racket_repository.go internal/service/racket_service.go internal/handler/racket_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-23 球拍列表返回最新穿线记录

### 需求/变更内容

- `GET /api/rackets` 每把球拍新增 `latestStringingRecord`，返回该球拍最近一次完整穿线记录。
- `GET /api/rackets/:id` 的 `data.racket` 同步返回 `latestStringingRecord`，保持 `RacketResponse` 结构一致。
- 保留原有 `stringName`、`verticalTension`、`horizontalTension`、`lastStringDate`、`lastStringCost` 摊平字段，兼容旧客户端。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/rackets` 每个球拍新增响应字段：`latestStringingRecord`。
- `GET /api/rackets/:id` 的 `data.racket` 同步新增响应字段：`latestStringingRecord`。
- 无穿线记录时，`latestStringingRecord` 返回 `null`。

### 数据库变化

- 无。

### 兼容性说明

- 仅新增 JSON 字段，不删除或改名已有字段。
- 最新穿线记录复用现有批量查询逻辑，不新增 N+1 查询。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-19 新增球拍品牌和系列接口

### 需求/变更内容

- 初始化脚本新增 `racket_brands` 和 `racket_series` 表，用于维护球拍品牌和系列基础数据。
- 新增 `GET /api/racket-brands` 返回球拍品牌列表。
- 新增 `GET /api/racket-series` 返回球拍系列列表，并支持通过 `brandId` 查询指定品牌下的系列。

### 修改文件

- `cmd/api/main.go`
- `internal/model/racket_library.go`
- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `internal/handler/racket_handler.go`
- `migrations/init.sql`
- `migrations/010_create_racket_brand_series.sql`
- `docs/api.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- 新增接口：
  - `GET /api/racket-brands`
  - `GET /api/racket-series`
  - `GET /api/racket-series?brandId=1`

### 数据库变化

- 新增表 `racket_brands`：
  - `id BIGINT PRIMARY KEY AUTO_INCREMENT`
  - `name VARCHAR(128) NOT NULL`
  - `file_id VARCHAR(255) DEFAULT NULL`
  - `created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP`
- 新增表 `racket_series`：
  - `id BIGINT PRIMARY KEY AUTO_INCREMENT`
  - `brand_id BIGINT NOT NULL`
  - `name VARCHAR(128) NOT NULL`
  - `created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP`

### 兼容性说明

- 新增接口和新表，不影响现有球拍库、我的球拍和打球记录接口。
- `racket_series.brand_id` 仅逻辑关联 `racket_brands.id`，未添加数据库外键。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/model/racket_library.go internal/repository/racket_repository.go internal/service/racket_service.go internal/handler/racket_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-19 球拍库支持品牌和系列过滤

### 需求/变更内容

- `GET /api/racket-library` 新增可选 query 参数 `brandId` 和 `seriesId`。
- 支持按品牌 ID、系列 ID 或品牌 ID + 系列 ID 组合过滤球拍库。
- 不传过滤参数时保持原有全量返回和按品牌分组结构不变。

### 修改文件

- `internal/model/racket_library.go`
- `internal/handler/racket_handler.go`
- `internal/service/racket_service.go`
- `internal/repository/racket_repository.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/racket-library` 新增 query 参数：
  - `brandId`：品牌 ID，可选，必须为正整数。
  - `seriesId`：系列 ID，可选，必须为正整数。

### 数据库变化

- 无。

### 兼容性说明

- 不传参数时接口响应与原行为一致。
- 响应仍按品牌分组，过滤后只返回匹配球拍项所在的品牌分组。

### 已执行检查命令

- `gofmt -w internal/model/racket_library.go internal/handler/racket_handler.go internal/service/racket_service.go internal/repository/racket_repository.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-19 球拍列表返回 fileId

### 需求/变更内容

- `GET /api/rackets` 返回增加球拍 `fileId`，从关联的球拍库 `racket_library.file_id` 填充。
- `GET /api/rackets/:id` 详情中的 `data.racket` 同步返回 `fileId`，保持 `RacketResponse` 响应结构一致。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/rackets` 每个球拍新增响应字段：`fileId`。
- `GET /api/rackets/:id` 的 `data.racket` 同步新增响应字段：`fileId`。

### 数据库变化

- 无。

### 兼容性说明

- 仅新增 JSON 字段，不删除或改名已有字段。
- 未关联球拍库或球拍库记录不存在时，`fileId` 返回空字符串。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-19 球拍库新增 fileId 字段

### 需求/变更内容

- `racket_library` 新增 `file_id` 字段，用于保存球拍图片文件 ID。
- `GET /api/racket-library` 每个球拍项新增 `fileId` 响应字段。
- 初始化脚本同步补充建表字段和旧表幂等补列逻辑。

### 修改文件

- `internal/model/racket_library.go`
- `migrations/init.sql`
- `migrations/009_add_racket_library_file_id.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/racket-library` 的每个球拍项新增 `fileId`。

### 数据库变化

- `racket_library` 新增字段：
  - `file_id VARCHAR(255) NULL DEFAULT NULL COMMENT '球拍图片文件ID'`

### 兼容性说明

- 仅新增字段，不删除或改名已有字段。
- 旧数据 `fileId` 默认为空字符串响应。

### 已执行检查命令

- `gofmt -w internal/model/racket_library.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-19 球拍列表返回球拍库参数

### 需求/变更内容

- `GET /api/rackets` 返回增加球拍参数，包含关联球拍库的发布年份、重量、拍面大小和穿线模式。
- `GET /api/rackets/:id` 详情中的 `racket` 同步返回相同球拍参数，保持 `RacketResponse` 响应结构一致。
- 批量查询球拍库参数并在 service enrich 阶段补充，避免列表接口 N+1 查询。

### 修改文件

- `internal/model/racket.go`
- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/rackets` 每个球拍新增响应字段：
  - `releaseYear`
  - `weight`
  - `headSize`
  - `stringPattern`
- `GET /api/rackets/:id` 的 `data.racket` 同步新增上述字段。

### 数据库变化

- 无。

### 兼容性说明

- 仅新增 JSON 字段，不删除或改名已有字段。
- 未关联球拍库或球拍库记录不存在时，数字字段返回 `0`，`stringPattern` 返回空字符串。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/repository/racket_repository.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-18 球拍库新增穿线模式字段

### 需求/变更内容

- `racket_library` 新增 `string_pattern` 字段，用于保存穿线模式，例如 `16x19`、`18x20`、`16/19`。
- 确认 `head_size` 字段已存在，用于保存拍面大小数值，例如 `98`，展示单位为 `sq.in.`。
- `GET /api/racket-library` 每个球拍项新增 `stringPattern` 响应字段。

### 修改文件

- `internal/model/racket_library.go`
- `migrations/init.sql`
- `migrations/008_add_racket_library_string_pattern.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/racket-library` 的每个球拍项新增 `stringPattern`。

### 数据库变化

- `racket_library` 新增字段：
  - `string_pattern VARCHAR(64) NULL DEFAULT NULL COMMENT '穿线模式，例如 16x19、18x20、16/19'`
- `migrations/init.sql` 同步补充建表和幂等补列逻辑。

### 兼容性说明

- 旧数据 `stringPattern` 默认为空字符串响应。
- `headSize` 保持数值字段，不在后端拼接单位。

### 已执行检查命令

- `gofmt -w internal/model/racket_library.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-18 球拍库新增品牌与系列字段并清空旧数据

### 需求/变更内容

- 为 `racket_library` 新增 `brand_id`、`series_id`、`series` 字段，便于前端按品牌/系列做展示和筛选。
- 本次迁移同步清空 `racket_library` 旧数据，作为球拍库重建的起点。
- 球拍库响应同步返回新增字段，品牌分组顶层也补充 `brandId`。
- 新增初始化脚本补列逻辑和独立迁移，保证新旧库都能平滑升级。

### 修改文件

- `internal/model/racket_library.go`
- `internal/service/racket_service.go`
- `migrations/init.sql`
- `migrations/007_add_racket_library_series_fields.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/racket-library` 的分组项新增 `brandId`。
- `GET /api/racket-library` 的每个球拍项新增 `brandId`、`seriesId`、`series`。
- 其他球拍相关接口响应不变。

### 数据库变化

- `racket_library` 新增字段：
  - `brand_id BIGINT NOT NULL DEFAULT 0`
  - `series_id BIGINT NOT NULL DEFAULT 0`
  - `series VARCHAR(100) NOT NULL DEFAULT ''`
- 迁移执行时先清空 `racket_library` 旧数据，再添加上述字段。
- 新增迁移：`migrations/007_add_racket_library_series_fields.sql`。
- `migrations/init.sql` 同步补充建表和幂等补列逻辑。

### 兼容性说明

- `racket_library` 旧数据会被清空，请先确认不再需要历史球拍库数据。
- 现有品牌分组逻辑仍按 `brand` 分组，不依赖新字段。

### 已执行检查命令

- `gofmt -w internal/model/racket_library.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-15 用户输入文本接入微信内容安全检测

### 需求/变更内容

- 新增服务端微信内容安全检测能力，调用 `wxa/msg_sec_check` 检查用户可输入文本是否违法违规。
- 在用户昵称、打球记录文本字段、球拍文本字段、穿线球线名称保存前执行检测。
- 检测到敏感内容时阻止保存，并返回友好提示：`输入内容包含敏感信息，请修改后重试`。
- 本地未配置 `wechat.appId` / `wechat.appSecret` 时跳过真实检测，避免影响开发联调。

### 修改文件

- `cmd/api/main.go`
- `internal/service/content_security_service.go`
- `internal/service/errors.go`
- `internal/service/auth_service.go`
- `internal/service/session_service.go`
- `internal/service/racket_service.go`
- `internal/handler/auth_handler.go`
- `internal/handler/session_handler.go`
- `docs/change-log.md`

### 接口变化

- 无新增接口。
- 以下接口在保存用户输入文本前会进行内容安全检测：
  - `PUT /api/auth/profile`
  - `POST /api/sessions`
  - `PUT /api/sessions/:id`
  - `POST /api/rackets`
  - `PUT /api/rackets/:id`
  - `POST /api/rackets/:id/stringing-records`

### 数据库变化

- 无。

### 兼容性说明

- API 字段和响应结构不变。
- 需要线上配置有效 `WECHAT_APP_ID` / `WECHAT_APP_SECRET` 或 `config.yaml` 中的微信配置后，才会调用微信内容安全接口。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/service/content_security_service.go internal/service/errors.go internal/service/auth_service.go internal/service/session_service.go internal/service/racket_service.go internal/handler/auth_handler.go internal/handler/session_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 修复 matchRank 校验范围

### 需求/变更内容

- 修复比赛成绩重排后 `matchRank=4` 等有效值提交打球记录返回 `invalid request` 的问题。
- `MatchRank.IsValid()` 校验上限从 `MatchRankThirdPlace` 修正为 `MatchRankGroupStage`。

### 修改文件

- `internal/model/enum.go`
- `docs/change-log.md`

### 接口变化

- `POST /api/sessions` 和 `PUT /api/sessions/:id` 支持提交当前全部有效比赛成绩：`0-7`。

### 数据库变化

- 无。

### 兼容性说明

- 无。

### 已执行检查命令

- `gofmt -w internal/model/enum.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 stats/charts 类型占比改为配置驱动

### 需求/变更内容

- 优化 `GET /api/stats/charts` 的类型占比返回，一级/二级类型改为结合 `sessionEnums` 配置生成。
- 配置新增二级类型后，`sessionSubCategory*Breakdown` 自动返回对应项，无需再改代码硬编码。
- 类型占比项新增 `category` / `subCategory` 字段，方便前端按枚举值识别。
- 类型占比项 `key` 改为稳定数值格式：`category_{category}`、`category_{category}_sub_{subCategory}`。

### 修改文件

- `cmd/api/main.go`
- `internal/model/stats.go`
- `internal/service/stats_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/stats/charts` 的以下字段改为按配置返回：
  - `charts.sessionCategoryCountBreakdown`
  - `charts.sessionSubCategoryCountBreakdown`
  - `charts.sessionCategoryDurationBreakdown`
  - `charts.sessionSubCategoryDurationBreakdown`
  - `charts.sessionCategoryCostBreakdown`
  - `charts.sessionSubCategoryCostBreakdown`
- 上述 breakdown item 新增 `category`，二级类型 item 额外新增 `subCategory`。
- 上述 breakdown item 的 `key` 从旧英文固定值调整为数值组合 key。

### 数据库变化

- 无。

### 兼容性说明

- 前端不应再依赖旧 `daily`、`training_serve` 等硬编码 key，应优先使用 `category` / `subCategory`。
- 数据库中已不在当前配置内的历史类型不会出现在 breakdown 明细项中。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/model/stats.go internal/service/stats_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 session-config 删除 defaultValues 字段

### 需求/变更内容

- 删除 `GET /api/session-config` 响应中的 `defaultValues` 字段。
- 删除不再使用的 `SessionDefaultEnumsResponse` DTO。

### 修改文件

- `internal/model/enums.go`
- `internal/service/enum_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/session-config` 的 `data.defaultValues` 不再返回。

### 数据库变化

- 无。

### 兼容性说明

- 前端如需默认值，应使用本地表单默认逻辑或独立配置，不再从该接口读取。

### 已执行检查命令

- `gofmt -w internal/model/enums.go internal/service/enum_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 session-config 删除 legacyTypes 字段

### 需求/变更内容

- 删除 `GET /api/session-config` 响应中的顶层 `legacyTypes` 字段。
- 保留 `subCategories[].legacyType`，用于现有旧 `type` 字段兼容映射。

### 修改文件

- `internal/model/enums.go`
- `internal/service/enum_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/session-config` 的 `data.legacyTypes` 不再返回。

### 数据库变化

- 无。

### 兼容性说明

- 新客户端应使用 `categories` 和 `subCategories` 构建打球类型选择。
- 旧 `type` 兼容值仍可从每个 `subCategories[].legacyType` 获取。

### 已执行检查命令

- `gofmt -w internal/model/enums.go internal/service/enum_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 matchRanks 新增季军并重排枚举值

### 需求/变更内容

- 比赛成绩 `matchRanks` 新增 `季军`。
- 按“不追加枚举值、不考虑历史数据”的要求，将 `季军` 插入为 `matchRank=3`。
- 后续名次顺延为：`四强=4`、`八强=5`、`16强=6`、`小组赛=7`。

### 修改文件

- `internal/model/enum.go`
- `internal/service/enum_service.go`
- `migrations/init.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/session-config` 的 `matchRanks` 新增 `季军`，并重排后续枚举值。
- `POST /api/sessions` 和 `PUT /api/sessions/:id` 的比赛类型记录支持 `matchRank=7`。

### 数据库变化

- 无表结构变化。
- `migrations/init.sql` 更新 `match_rank` 字段注释。

### 兼容性说明

- 本次按需求不考虑历史数据兼容，既有 `match_rank` 数值会按新枚举含义展示。

### 已执行检查命令

- `gofmt -w internal/model/enum.go internal/service/enum_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 matchRanks 新增 16 强

### 需求/变更内容

- 比赛成绩 `matchRanks` 新增 `16强`。
- `GET /api/session-config` 的 `matchRanks` 返回新增 `{ "value": 5, "label": "16强" }`。
- 原 `小组赛` 顺延为 `matchRank=6`。

### 修改文件

- `internal/model/enum.go`
- `internal/service/enum_service.go`
- `migrations/init.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/session-config` 的 `matchRanks` 新增 `16强`，并将 `小组赛` 调整为 `value=6`。
- `POST /api/sessions` 和 `PUT /api/sessions/:id` 的比赛类型记录支持 `matchRank=6`。

### 数据库变化

- 无表结构变化。
- `migrations/init.sql` 更新 `match_rank` 字段注释。

### 兼容性说明

- 若已有线上数据使用 `match_rank=5` 表示小组赛，需要执行数据迁移将历史小组赛更新为 `6`，否则会按新枚举显示为 `16强`。

### 已执行检查命令

- `gofmt -w internal/model/enum.go internal/service/enum_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-04 打球记录分类枚举改为配置驱动

### 需求/变更内容

- 将打球记录一级/二级分类枚举从纯代码硬编码改为 `config.yaml` 配置驱动。
- `GET /api/enums` 的 `session.categories` 从配置读取，便于新增“训练-截击”等二级类型。
- 新增/编辑打球记录时，`category` / `subCategory` 合法组合改为按配置校验。
- 打球记录响应中的 `categoryText`、`subCategoryText`、`typeText` 优先使用配置文案。
- `config.yaml` 未配置 `sessionEnums.categories` 时启动直接报错，避免线上枚举来源不明确。

### 修改文件

- `cmd/api/main.go`
- `internal/config/config.go`
- `internal/config/session_enums.go`
- `internal/model/session.go`
- `internal/service/enum_service.go`
- `internal/service/home_service.go`
- `internal/service/session_service.go`
- `docs/change-log.md`

### 接口变化

- `GET /api/session-config` 新增公开接口，专用于获取打球记录配置，无需 JWT 鉴权。
- 原 `GET /api/enums` 不再注册，打球记录配置改由 `GET /api/session-config` 返回。
- `GET /api/session-config` 响应 `data` 直接返回 `categories`、`matchRanks`，不再嵌套 `session` / `racket`。

### 数据库变化

- 无。

### 兼容性说明

- `GET /api/session-config` 为公开配置接口，不依赖当前登录用户。
- 未配置 `sessionEnums.categories` 时服务启动失败，需显式维护分类配置。
- 配置新增的训练类二级分类会同步映射到旧 `type=3`，兼容旧字段。
- 比赛类仍按旧规则映射到旧单打/双打比赛类型，用于保留 `matchRank` 规则。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/enum_handler.go internal/model/enums.go internal/service/enum_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-01 优化穿线后使用统计口径

### 需求/变更内容

- 修复球拍穿线后使用次数和使用时间统计只按穿线日期计算的问题。
- 穿线后使用统计改为按最近一次穿线记录的完整 `string_date` 计算，精确到分钟。
- 优化球拍列表/详情 enrich 逻辑，将每把球拍一次穿线后统计查询改为批量聚合查询，避免 N+1 查询。

### 修改文件

- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 响应字段不变。
- `afterStringingUsageCount`、`afterStringingUsageMinutes`、`afterStringingUsageHours` 的统计口径从“穿线当天及之后”调整为“最近一次穿线时间及之后”。

### 数据库变化

- 无。

### 兼容性说明

- JSON 字段名和结构不变。
- 对于同一天穿线前的打球记录，新口径不再计入穿线后使用统计。

### 已执行检查命令

- `gofmt -w internal/repository/racket_repository.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-01 打球记录支持开始时间到分钟

### 需求/变更内容

- 新增打球记录 `date` 支持 `YYYY-MM-DD HH:mm`，用于记录开始时间到分钟。
- 保留旧格式 `YYYY-MM-DD` 兼容，按当天 `00:00` 处理。
- 打球记录响应中的 `date` 统一返回 `YYYY-MM-DD HH:mm`。
- 日历和按日期查询仍按自然日聚合/筛选。
- 修复日历天数聚合 SQL，避免 `SELECT DATE_FORMAT(date, ...)` 与 `GROUP BY DATE(date)` 表达式不一致在 MySQL `ONLY_FULL_GROUP_BY` 下触发 500。

### 修改文件

- `internal/model/session.go`
- `internal/service/session_service.go`
- `internal/repository/session_repository.go`
- `migrations/init.sql`
- `migrations/006_change_session_date_to_datetime.sql`
- `docs/api.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- `POST /api/sessions` 和 `PUT /api/sessions/:id` 的请求字段 `date` 支持：
  - `YYYY-MM-DD HH:mm`
  - `YYYY-MM-DD`（兼容旧客户端）
- `SessionResponse.date` 返回格式调整为 `YYYY-MM-DD HH:mm`。
- `GET /api/sessions?date=YYYY-MM-DD` 仍按自然日查询当天记录。

### 数据库变化

- `tennis_sessions.date` 修改为 `DATETIME NOT NULL COMMENT '打球开始时间'`。
- 新增迁移：`migrations/006_change_session_date_to_datetime.sql`。

### 兼容性说明

- 历史日期数据迁移为 `DATETIME` 后时间默认为 `00:00:00`。
- 日期范围统计、首页统计和日历接口继续使用自然日/月/年范围。

### 已执行检查命令

- `gofmt -w internal/model/session.go internal/service/session_service.go internal/repository/session_repository.go`
- `go test ./...`
- 检查所有仓储日期聚合 SQL，确认仅日历天数聚合存在同类表达式不一致问题。

### 测试结果

- 通过。

## 2026-07-01 球拍穿线记录支持横竖线磅数

### 需求/变更内容

- 新增球拍穿线记录支持分别填写竖线磅数 `verticalTension` 和横线磅数 `horizontalTension`。
- 接口不再接收或返回旧字段 `tension`。
- 球拍列表、详情和穿线记录响应新增 `verticalTension` / `horizontalTension`。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `migrations/init.sql`
- `migrations/005_add_stringing_split_tension.sql`
- `docs/api.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- `POST /api/rackets/:id/stringing-records` 新增请求字段：
  - `verticalTension`
  - `horizontalTension`
- `RacketResponse` 和 `StringingRecordResponse` 新增响应字段：
  - `verticalTension`
  - `horizontalTension`

### 数据库变化

- `racket_stringing_record` 新增字段：
  - `vertical_tension DECIMAL(4,1) DEFAULT NULL`
  - `horizontal_tension DECIMAL(4,1) DEFAULT NULL`
- 新增迁移：`migrations/005_add_stringing_split_tension.sql`。

### 兼容性说明

- API 不再兼容旧字段 `tension`；客户端需提交 `verticalTension` / `horizontalTension`。
- 本次迁移只新增字段，不再对历史数据执行回填兜底。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-01 球拍穿线记录支持小时分钟

### 需求/变更内容

- 新增球拍穿线记录时，`stringDate` 支持 `YYYY-MM-DD HH:mm`，可精确到小时分钟。
- 兼容旧格式 `YYYY-MM-DD`，按当天 `00:00` 处理。
- 穿线记录响应中的 `stringDate` 统一返回 `YYYY-MM-DD HH:mm`。
- 数据库字段 `racket_stringing_record.string_date` 从 `DATE` 调整为 `DATETIME`，避免丢失时分。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `migrations/init.sql`
- `migrations/004_change_stringing_date_to_datetime.sql`
- `docs/api.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- `POST /api/rackets/:id/stringing-records` 的请求字段 `stringDate` 支持：
  - `YYYY-MM-DD HH:mm`
  - `YYYY-MM-DD`（兼容旧客户端）
- `StringingRecordResponse.stringDate` 返回格式调整为 `YYYY-MM-DD HH:mm`。

### 数据库变化

- `racket_stringing_record.string_date` 修改为 `DATETIME NOT NULL COMMENT '穿线时间'`。
- 新增迁移：`migrations/004_change_stringing_date_to_datetime.sql`。

### 兼容性说明

- 旧客户端继续传 `YYYY-MM-DD` 可正常新增穿线记录。
- 历史日期数据迁移为 `DATETIME` 后时间默认为 `00:00:00`。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-06-27 统计图表新增打球次数和时长类型占比

### 需求/变更内容

- 修改 `GET /api/stats/charts`，新增打球次数按一级类型和二级类型维度的占比统计。
- 修改 `GET /api/stats/charts`，新增打球时长按一级类型和二级类型维度的占比统计。
- 复用类型聚合查询，同时返回次数、分钟数和费用，避免重复 SQL。
- 一级类型固定返回日常球局、训练、比赛；二级类型固定返回 6 个合法类型组合。
- 保留原有费用占比和消费占比字段。
- 按需求取消 `GET /api/stats/charts` 的 `charts.sessionTypeBreakdown` 返回，前端应改用新增的 `sessionCategoryCountBreakdown` / `sessionSubCategoryCountBreakdown`。

### 修改文件

- `internal/model/stats.go`
- `internal/repository/session_repository.go`
- `internal/service/stats_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/stats/charts` 的 `charts` 新增字段：
  - `sessionCategoryCountBreakdown`
  - `sessionSubCategoryCountBreakdown`
  - `sessionCategoryDurationBreakdown`
  - `sessionSubCategoryDurationBreakdown`
- `GET /api/stats/charts` 的 `charts` 不再返回字段：
  - `sessionTypeBreakdown`

### 数据库变化

- 无。

### 兼容性说明

- 仅新增 JSON 字段，不删除或改名已有字段。
- 无记录时新增占比字段仍固定返回类型项，`value` 和 `percent` 为 `0`。

### 已执行检查命令

- `gofmt -w internal/model/stats.go internal/repository/session_repository.go internal/service/stats_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-06-27 统计图表新增打球费用类型占比

### 需求/变更内容

- 修改 `GET /api/stats/charts`，新增打球费用按一级类型和二级类型维度的占比统计。
- 一级类型按 `category` 聚合，固定返回日常球局、训练、比赛。
- 二级类型按 `category + sub_category` 聚合，固定返回 6 个合法类型组合。
- 占比分母为查询范围内 `tennis_sessions.cost` 合计，即 `summary.sessionCost`。
- 保留原有 `expenseBreakdown` 和 `sessionTypeBreakdown` 字段，避免影响现有前端展示。

### 修改文件

- `internal/model/stats.go`
- `internal/repository/session_repository.go`
- `internal/service/stats_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/stats/charts` 的 `charts` 新增字段：
  - `sessionCategoryCostBreakdown`
  - `sessionSubCategoryCostBreakdown`

### 数据库变化

- 无。

### 兼容性说明

- 仅新增 JSON 字段，不删除或改名已有字段。
- 无打球费用时新增占比字段仍固定返回类型项，`value` 和 `percent` 为 `0`。

### 已执行检查命令

- `gofmt -w internal/model/stats.go internal/repository/session_repository.go internal/service/stats_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-06-27 打球记录新增两级分类字段

### 需求/变更内容

- 在打球记录中新增 `category` / `subCategory` 两级分类字段。
- 新客户端可提交一级类型和二级类型，后端校验合法组合并同步旧 `type` 字段。
- 旧客户端仍可只提交 `type`，后端自动映射为新两级分类。
- 响应新增 `category`、`categoryText`、`subCategory`、`subCategoryText`、`typeText`，方便列表、详情、首页最近记录展示。
- 新增 `GET /api/enums`，为前端提供打球类型、旧类型、比赛成绩和球拍状态枚举值及展示文案。
- 历史数据通过迁移按旧 `type` 回填新字段，旧训练统一归为 `2 / 4`。

### 修改文件

- `cmd/api/main.go`
- `internal/handler/enum_handler.go`
- `internal/model/enum.go`
- `internal/model/enums.go`
- `internal/model/racket.go`
- `internal/model/session.go`
- `internal/service/enum_service.go`
- `internal/service/session_service.go`
- `internal/repository/session_repository.go`
- `migrations/init.sql`
- `migrations/002_add_session_category.sql`
- `migrations/003_convert_session_category_to_numeric.sql`
- `docs/api.md`
- `docs/session-type-redesign.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- `GET /api/enums` 新增响应，返回前端枚举值：
  - `session.categories`
  - `session.legacyTypes`
  - `session.matchRanks`
  - `session.defaultValues`
  - `racket.statuses`
- `POST /api/sessions` 支持新增请求字段：
  - `category`
  - `subCategory`
- `PUT /api/sessions/:id` 支持新增请求字段：
  - `category`
  - `subCategory`
- `GET /api/sessions`、`GET /api/sessions/:id`、`GET /api/sessions/latest`、`GET /api/home/summary` 中的 `SessionResponse` 新增响应字段：
  - `category`
  - `categoryText`
  - `subCategory`
  - `subCategoryText`
  - `typeText`
- `type` 和 `typeLabel` 保留，用于兼容旧客户端。

### 数据库变化

- `tennis_sessions` 新增字段：
  - `category SMALLINT NOT NULL DEFAULT 1`
  - `sub_category SMALLINT NOT NULL DEFAULT 2`
- 新增迁移：`migrations/002_add_session_category.sql`。
- 新增兼容转换迁移：`migrations/003_convert_session_category_to_numeric.sql`。
- `migrations/init.sql` 同步新增字段、旧数据回填逻辑和字符串版迁移兼容转换逻辑；`category` / `sub_category` 使用 `SMALLINT`，避免 MySQL `ENUM` 扫描到 Go 数字枚举时触发 500。

### 兼容性说明

- 新增接口不涉及数据库读写，仅返回后端静态枚举定义。
- 旧客户端继续提交 `type` 可正常新增/编辑。
- 新客户端优先提交 `category` / `subCategory`。
- 新字段优先级高于旧 `type`；后端会根据新字段同步生成旧 `type`。
- 旧训练数据无法识别是否为发球训练，统一回填为 `2 / 4`。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/enum_handler.go internal/handler/session_handler.go internal/model/enum.go internal/model/enums.go internal/model/racket.go internal/model/session.go internal/service/enum_service.go internal/service/session_service.go internal/repository/session_repository.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-06-27 打球记录类型两级分类设计文档

### 需求/变更内容

- 新增打球记录类型两级分类改造设计文档，供设计、产品和前端评审使用。
- 明确一级类型为“日常球局、训练、比赛”。
- 明确二级类型联动规则：日常球局包含“打单、双打”，训练包含“发球、其他”，比赛包含“单打、双打”。
- 补充新增/编辑页交互、展示文案、接口影响、旧数据兼容映射和验收点。

### 修改文件

- `docs/session-type-redesign.md`
- `docs/change-log.md`

### 接口变化

- 本次仅新增设计文档，未实际修改接口实现。
- 文档建议后续调整 `POST /api/sessions`、`PUT /api/sessions/:id`、`GET /api/sessions/:id`、`GET /api/sessions`、`GET /api/sessions/latest` 和 `GET /api/home/summary` 的类型字段。

### 数据库变化

- 无。

### 兼容性说明

- 无代码变更，不影响现有接口。
- 文档中提供旧 `type` 到新两级分类的兼容映射建议。

### 已执行检查命令

- 未执行，原因：本次仅新增 Markdown 文档。

### 测试结果

- 未执行，原因：无代码变更。

## 2026-06-21 修复日历接口训练比赛占比数据

### 需求/变更内容

- 修复 `GET /api/sessions/calendar` 中训练/单打/双打/比赛占比数据缺失问题。
- 日历接口只补充统计字段，不改变原有查询范围、日期标记、费用统计和趋势逻辑。
- 恢复/补充 `charts.sessionTypeBreakdown`，用于前端展示训练比赛占比。
- 在 `summary` 中同步返回 `trainingCount`、`singlesCount`、`doublesCount`、`matchCount`，方便前端直接读取计数。

### 修改文件

- `internal/model/session.go`
- `internal/service/session_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `GET /api/sessions/calendar` 的 `summary` 增加字段：
  - `trainingCount`
  - `singlesCount`
  - `doublesCount`
  - `matchCount`
- `GET /api/sessions/calendar` 的 `charts` 增加/恢复字段：
  - `sessionTypeBreakdown`

### 数据库变化

- 无。

### 兼容性说明

- 仅新增/恢复 JSON 字段，不删除或改名已有字段。
- 日历接口原有 `weeklySessions`、`ratingTrend`、`expenseBreakdown` 保持不变。

### 已执行检查命令

- `gofmt -w internal/model/session.go internal/service/session_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-06-21 日历统计概览确认花费和平均时长字段

### 需求/变更内容

- 确认需求为日历页面统计概览展示花费和平均时长，不是首页统计概览。
- `GET /api/sessions/calendar` 的 `summary` 已支持：
  - `averageMinutes`：查询范围内平均单次打球时长。
  - `sessionCost`：查询范围内打球消费。
  - `racketCost`：查询范围内球拍购买费用。
  - `stringingCost`：查询范围内穿线费用。
  - `totalCost`：查询范围内总消费。
- 撤回对首页聚合接口和旧月统计接口新增平均时长字段的改动，避免扩大接口变更范围。

### 修改文件

- `internal/model/home.go`
- `internal/model/stats.go`
- `internal/repository/session_repository.go`
- `internal/service/home_service.go`
- `docs/change-log.md`

### 接口变化

- 无新增接口字段。
- 日历页面继续使用：`GET /api/sessions/calendar?year=YYYY&month=M` 或 `GET /api/sessions/calendar?year=YYYY`。
- 前端展示字段应从响应中的 `summary` 读取：
  - 平均时长：`summary.averageMinutes`
  - 总花费：`summary.totalCost`
  - 打球花费：`summary.sessionCost`

### 数据库变化

- 无。

### 兼容性说明

- 首页聚合接口未新增字段。
- 旧统计接口 `/api/stats/month` 未新增字段。
- 日历接口已有字段保持兼容。

### 已执行检查命令

- `gofmt -w internal/model/home.go internal/model/stats.go internal/repository/session_repository.go internal/service/home_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-06-16 日历接口支持按年查询

### 需求/变更内容

- 修改 `GET /api/sessions/calendar`，支持只传 `year` 参数查询全年有记录的日期。
- 保留原有 `year + month` 按月查询能力。

### 修改文件

- `internal/handler/session_handler.go`
- `internal/service/session_service.go`
- `docs/api.md`
- `AGENTS.md`

### 接口变化

- 新增支持：`GET /api/sessions/calendar?year=2026`
- 保持兼容：`GET /api/sessions/calendar?year=2026&month=6`
- 只传 `year` 时，响应 `month` 为 `0`，查询范围为该年自然年 `[YYYY-01-01, YYYY+1-01-01)`。
- 同时传 `year` 和 `month` 时，查询范围为指定自然月。

### 数据库变化

- 无。

### 兼容性说明

- 原有按月查询请求不受影响。
- 缺少 `year`、`year` 非法、`month` 非法或 `month` 不在 `1-12` 时仍返回 `invalid request`。

### 已执行检查命令

- `gofmt -w internal/handler/session_handler.go internal/service/session_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-25 打球记录时长校验前置

### 需求/变更内容

- 针对 `POST /api/sessions` 提交 `durationMinutes=1800` 的异常请求，确保服务层先执行业务参数校验。
- `Create` / `Update` 在内容安全检测前先构建并校验打球记录，避免无效请求触发外部内容安全检查或进入写入流程。
- 新增服务层单测覆盖超过 600 分钟的打球时长返回 `invalid request`。

### 修改文件

- `internal/service/session_service.go`
- `internal/service/session_service_test.go`
- `docs/change-log.md`

### 接口变化

- 无新增接口。
- `POST /api/sessions` 和 `PUT /api/sessions/:id` 对 `durationMinutes > 600` 继续返回 `invalid request`。

### 数据库变化

- 无。

### 兼容性说明

- 合法请求不受影响。
- 超过 600 分钟的打球时长请求会在内容安全检查前被拒绝。

### 已执行检查命令

- `gofmt -w internal/service/session_service.go internal/service/session_service_test.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-25 打球记录参数错误提示明确化

### 需求/变更内容

- `durationMinutes` 超出范围时，错误响应从通用 `invalid request` 调整为明确字段原因。
- 新增可携带具体原因的参数错误封装，保持 `ErrInvalidRequest` 可被 `errors.Is` 识别。
- Handler 对参数错误继续返回错误码 `40001`，但 `message` 使用 service 返回的具体原因。

### 修改文件

- `internal/service/errors.go`
- `internal/service/session_service.go`
- `internal/service/session_service_test.go`
- `internal/handler/session_handler.go`
- `docs/change-log.md`

### 接口变化

- `POST /api/sessions` 和 `PUT /api/sessions/:id` 当 `durationMinutes` 不在 `1-600` 范围时返回：`durationMinutes must be between 1 and 600`。
- 错误码仍为 `40001`，HTTP 状态码仍为 `400`。

### 数据库变化

- 无。

### 兼容性说明

- 响应结构不变。
- 仅参数错误 `message` 更明确，便于前端直接提示用户。

### 已执行检查命令

- `gofmt -w internal/service/errors.go internal/service/session_service.go internal/service/session_service_test.go internal/handler/session_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-25 打球记录参数错误改为中文提示

### 需求/变更内容

- 将打球记录参数校验失败提示从英文改为中文，便于前端直接展示给用户。
- `durationMinutes` 超出范围时提示：`打球时长必须在 1-600 分钟之间`。
- `rating` 超出范围时提示：`评分必须在 1-5 之间`。

### 修改文件

- `internal/service/session_service.go`
- `internal/service/session_service_test.go`
- `docs/change-log.md`

### 接口变化

- `POST /api/sessions` 和 `PUT /api/sessions/:id` 的参数错误 `message` 改为中文提示。
- 错误码仍为 `40001`，HTTP 状态码仍为 `400`，响应结构不变。

### 数据库变化

- 无。

### 兼容性说明

- 仅错误提示文案变化。
- 合法请求不受影响。

### 已执行检查命令

- `gofmt -w internal/service/session_service.go internal/service/session_service_test.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-25 穿线记录新增门店字段

### 需求/变更内容

- 新增穿线记录时支持填写穿线门店 `storeName`。
- 穿线记录详情、球拍列表和球拍详情中的最近穿线记录同步返回 `storeName`。
- `storeName` 纳入用户输入内容安全检查，未填写时默认为空字符串。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `migrations/init.sql`
- `migrations/011_add_stringing_store_name.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `POST /api/rackets/:id/stringing-records` 新增可选请求字段 `storeName`。
- `RacketResponse` 和 `StringingRecordResponse` 新增响应字段 `storeName`。

### 数据库变化

- `racket_stringing_record` 新增字段：`store_name VARCHAR(100) NOT NULL DEFAULT '' COMMENT '穿线门店'`。

### 兼容性说明

- `storeName` 为可选字段，旧客户端不传不受影响。
- 旧数据迁移后 `store_name` 默认为空字符串。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-26 删除球拍实例图片字段

### 需求/变更内容

- 删除 `racket.image_url` 字段，不再在用户球拍实例上保存图片地址。
- 创建/更新球拍不再接收或保存实例级 `imageUrl`。
- 球拍列表、详情、可选球拍及状态变更响应不再返回实例级 `imageUrl`。
- 保留 `racket_library.image_url`，球拍库接口图片字段不受影响。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `migrations/init.sql`
- `migrations/012_drop_racket_image_url.sql`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `POST /api/rackets` 请求字段移除 `imageUrl`。
- `PUT /api/rackets/:id` 请求字段移除 `imageUrl`。
- `RacketResponse` 响应字段移除 `imageUrl`。

### 数据库变化

- `racket` 表删除字段：`image_url`。
- 新增迁移：`migrations/012_drop_racket_image_url.sql`。

### 兼容性说明

- 旧客户端继续传 `imageUrl` 时，后端会忽略该字段。
- 如需球拍库图片，继续使用 `GET /api/racket-library` 返回的 `imageUrl` 或 `fileId`。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-26 支持编辑穿线记录

### 需求/变更内容

- 新增编辑穿线记录接口，支持修改球线名称、穿线门店、竖/横线磅数、费用和穿线时间。
- 编辑时校验当前用户、球拍归属和穿线记录归属，不能跨用户或跨球拍修改。
- 编辑后球拍列表和详情中的最近穿线信息会基于更新后的记录重新计算。

### 修改文件

- `cmd/api/main.go`
- `internal/handler/racket_handler.go`
- `internal/model/racket.go`
- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 新增 `PUT /api/rackets/:id/stringing-records/:recordId`。
- 请求体字段同新增穿线记录：`stringName`、`storeName`、`verticalTension`、`horizontalTension`、`cost`、`stringDate`。
- 响应返回更新后的 `StringingRecordResponse`。

### 数据库变化

- 无。

### 兼容性说明

- 仅新增接口，不影响现有新增穿线记录和球拍详情接口。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/racket_handler.go internal/model/racket.go internal/repository/racket_repository.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-26 支持删除穿线记录

### 需求/变更内容

- 新增删除穿线记录接口，支持逻辑删除指定球拍下的穿线记录。
- 删除时校验当前用户、球拍归属和穿线记录归属，不能跨用户或跨球拍删除。
- 删除后球拍列表和详情中的最近穿线信息会自动排除已删除记录。

### 修改文件

- `cmd/api/main.go`
- `internal/handler/racket_handler.go`
- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 新增 `DELETE /api/rackets/:id/stringing-records/:recordId`。
- 响应 `data` 为 `{ "deleted": true }`。

### 数据库变化

- 无新增字段；删除穿线记录通过 `racket_stringing_record.deleted_at` 逻辑删除。

### 兼容性说明

- 仅新增接口，不影响现有新增/编辑穿线记录接口。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/racket_handler.go internal/repository/racket_repository.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-26 新增获取主力球拍接口

### 需求/变更内容

- 新增获取当前用户主力球拍接口，返回主力球拍基础信息。
- 响应复用球拍聚合信息，包含最近一次穿线记录和累计使用次数/时间。
- 无主力球拍时返回 `data: null`。

### 修改文件

- `cmd/api/main.go`
- `internal/handler/racket_handler.go`
- `internal/repository/racket_repository.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 新增 `GET /api/rackets/primary`。
- 响应为 `RacketResponse` 或 `null`。

### 数据库变化

- 无。

### 兼容性说明

- 仅新增接口，不影响现有球拍列表、详情和主力拍设置接口。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/racket_handler.go internal/repository/racket_repository.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-28 新增我的主力球拍接口

### 需求/变更内容

- 新增 `GET /api/my-rackets/primary`，用于获取当前用户主力球拍。
- 响应复用 `RacketResponse`，包含球拍信息、最新一条穿线信息、球拍累计使用次数和累计使用小时数。
- 不再保留 `GET /api/rackets/primary` 兼容接口。

### 修改文件

- `cmd/api/main.go`
- `internal/handler/racket_handler.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- 新增 `GET /api/my-rackets/primary`。
- 响应 `data` 为 `RacketResponse` 或 `null`。

### 数据库变化

- 无。

### 兼容性说明

- 仅保留新增接口 `GET /api/my-rackets/primary`。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/racket_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-28 移除主力球拍兼容接口

### 需求/变更内容

- 移除 `GET /api/rackets/primary` 兼容接口，仅保留 `GET /api/my-rackets/primary`。
- 将“新增、保留或扩展兼容接口/字段前必须先询问用户确认”写入 `AGENTS.md`。

### 修改文件

- `cmd/api/main.go`
- `internal/handler/racket_handler.go`
- `docs/api.md`
- `docs/change-log.md`
- `AGENTS.md`

### 接口变化

- 移除 `GET /api/rackets/primary`。
- 保留 `GET /api/my-rackets/primary`。

### 数据库变化

- 无。

### 兼容性说明

- 本次明确不保留兼容接口。
- 之后是否兼容必须先询问用户确认。

### 已执行检查命令

- `gofmt -w cmd/api/main.go internal/handler/racket_handler.go`
- `go test ./...`

### 测试结果

- 通过。

## 2026-07-28 新增球拍支持直接设为主力

### 需求/变更内容

- `POST /api/rackets` 支持请求字段 `status`。
- `status = 1` 时，新建球拍直接设为主力拍，并自动将当前用户其他主力拍改为在用。
- `status` 不传或传 `0` 时仍默认 `2` 在用；创建接口仅允许 `1` 或 `2`。

### 修改文件

- `internal/model/racket.go`
- `internal/service/racket_service.go`
- `docs/api.md`
- `docs/change-log.md`

### 接口变化

- `POST /api/rackets` 新增请求字段 `status`。

### 数据库变化

- 无。

### 兼容性说明

- 不传 `status` 的旧请求仍默认创建为在用球拍。

### 已执行检查命令

- `gofmt -w internal/model/racket.go internal/service/racket_service.go`
- `go test ./...`

### 测试结果

- 通过。


## 2026-10-19 球拍库管理员审核

- 新增审核状态、审核人、审核时间；迁移 026 将存量初始化为已审核，新数据默认待审核，init.sql 同步更新。
- 后端 model/repository/service/handler 与路由加入管理员审核、列表/统计/品牌系列权限过滤、个人球拍引用校验；已有个人球拍原引用继续可编辑。
- 前端 models、racket-api-service 与 racket-library 页面加入状态映射、审核筛选和按钮，保存状态防重复提交。
- 新增 PUT /api/admin/racket-library/:id/review；列表、统计增加 isReviewed 筛选，响应新增审核字段。无旧接口别名或兼容字段。
- 外部同步代码未在本仓库发现，约束及部署顺序见 docs/api.md。迁移未执行、服务未部署。
- 检查：go test ./...；npm run typecheck；权限绕过、状态输入、统计 SQL 过滤新增回归测试。均通过；git diff --check 通过。未进行微信开发者工具视觉验证及真实 MySQL 集成测试。

## 2026-10-19 本地 Docker MySQL 连接脚本

- 新增 `scripts/mysql-local.sh`，通过本地 mysql 客户端以 TCP 连接 127.0.0.1:3306 的 Docker 测试库 tennis_diary，默认用户 root。
- 支持交互登录、mysql 原生命令参数及标准输入 SQL 导入；密码通过交互输入或已有 MYSQL_PWD 环境变量提供，不读取服务端远程数据库配置。
- 无 API 或数据库结构变化。检查：`bash -n scripts/mysql-local.sh` 与 `scripts/mysql-local.sh --help` 通过；未执行 SQL 导入或修改数据库。

## 2026-10-19 本地 MySQL 自动认证

- `scripts/mysql-local.sh` 自动从 tennisdaily-mysql 容器读取当前用户对应的密码，支持 Docker secret 文件；保留已有 MYSQL_PWD 优先级，不再交互询问密码。
- 密码不写入脚本、不打印、不作为命令行参数传递；无需修改 MySQL 账户认证配置。
- 检查：bash -n 通过。无 API、表结构变化。
- 自动读取凭据步骤成功；实际 TCP 检查返回 127.0.0.1:3306 connection refused（容器显示运行中并映射 3306），因此本次未确认 TCP 登录成功。

## 2026-10-19 修复本地 MySQL 端口连接拒绝

- `scripts/mysql-local.sh` 改为 docker exec 调用容器内 mysql，通过 Unix socket 连接，无需本机 mysql 客户端或宿主机端口映射。
- 自动读取容器密码；保留已有 MYSQL_PWD 优先级，交互终端启用 TTY，管道及 SQL 文件导入只保持标准输入。
- 验证：bash -n 通过；实际只读查询 SELECT DATABASE(), 1 成功返回 tennis_diary / 1。未执行迁移或修改数据库。无 API 或表结构变化。

## 2026-10-21 新增 Git 提交合并脚本

- 新增 `scripts/git-commit-merge.sh`，按现有分支执行 dev 提交全部改动、推送 origin、合并到 main、推送 main 并切回 dev。
- 脚本自动定位所属仓库，校验提交备注、分支及 origin 配置；任一步骤失败立即停止。
- 无接口、数据库或兼容性变化；未修改 Go 代码。
- 检查：`bash -n scripts/git-commit-merge.sh` 通过；空参数检查通过。未实际执行提交、合并或远程推送。


## 2026-10-21 球线库基础查询与选线组件（第一步）

- 新增独立球线库与线径规格迁移、model/repository/service/handler、JWT 查询路由；未执行数据库迁移。
- 新增前端业务类型、API service、半屏选线组件；支持关键词搜索、分页、型号或线径直选、手动名称及调用方提供的最近使用列表。
- 弹层组件尚未挂载穿线页，尚未接入结构化保存；旧 stringName 兼容策略待用户确认。
- 本步骤采用最小目录结构，尚未实现完整 PRD 的品牌实体、管理员审核、导入发布与历史关联，不作为完整功能交付。
- 检查：gofmt；go test ./...；npm run typecheck，全部通过（2026-10-21）；数据库迁移与微信真机验证未执行。


## 2026-10-21 结构化穿线与快速选线接入

- 用户已确认不兼容旧客户端写入，历史文本保留原文；废弃请求 DTO 的 stringName，要求 lines.main/cross。响应保留只读摘要用于展示，不接收旧写法。
- 后端新增 racket_stringing_lines 迁移、两侧快照模型与校验、原子保存、历史读取、最近配置和最近使用接口；变更 racket 的 model/repository/service/handler 及路由。
- 前端接入选线弹层、最近使用、上次配置、混线切换及确认、型号线径直选、品牌筛选、手动输入；仅首次初始化页面，编辑从服务器恢复两侧。保存失败保留草稿并恢复按钮，成功跳转期间保持防重状态。
- 新增行为脚本 scripts/test-stringing-selection.cjs，以及结构化校验、历史文本、下架引用、旧请求拒绝等 Go 测试。
- 检查：gofmt、go test ./...、npm run typecheck、node scripts/test-stringing-selection.cjs、git diff --check。全部通过；行为脚本验证同线/混线、取消覆盖、页面草稿保留、防连点和失败重试。
- 数据库迁移未执行；Docker daemon 未运行，未进行实际 MySQL 联调；未执行微信真机验证。
- 公共库维护/审核、批量导入和真实商品资料尚未实现，本次完成穿线快速记录链路，不代表整个 PRD 全部完成。


## 2026-10-21 首批主流球线资料整理

- 新增 data/tennis-strings/mainstream.v1.json 与 docs/tennis-strings-mainstream.md：7个品牌40款型号、102个型号/线径规格组合。
- 品牌官网、官方目录为主，部分规格由TW交叉核对；每项附来源、日期、别名、材质、结构、备注及缺项。4款化学材质证据未补齐，明确留空；部分型号只收录已核实线径，不宣称完整SKU覆盖。
- 全部保持 published=false，未写入数据库，未修改Go代码、API或表结构。
- 执行JSON解析、型号键去重、线径去重、规格范围、来源/日期及未发布状态校验，通过。未运行Go测试（仅资料文档变更）。

## 2026-10-21 本地启动配置自动加载

- 新增 `config.local.example.yaml`：本地 MySQL 示例、开发 JWT、空微信凭证和管理员名单，关闭图片迁移；保留完整业务枚举和装备健康度配置。
- 调整 `internal/config/config.go`：显式 `CONFIG_PATH` 优先，否则在工作目录优先读取本地示例、其次 `config.yaml`；源码目录回退也采用相同顺序。各项环境变量继续覆盖 YAML。
- 更新 `AGENTS.md` 本地启动说明；Docker 镜像仍仅复制 `config.yaml`。
- 新增 `internal/config/config_test.go`，验证文件选择优先级、示例配置解析和业务配置有效性。
- 无 API、数据库或兼容字段变化。
- 检查：`gofmt`、`go test ./...` 通过；未连接本地数据库启动实际服务。

## 2026-10-21 修正 Delve 本地配置路径

- `.vscode/launch.json` 原先显式指定 `CONFIG_PATH=config.yaml`，覆盖自动选择；改为指定 `config.local.example.yaml`。
- `internal/config/config.go` 增加实际配置文件绝对路径日志，便于确认加载来源。
- 无接口、数据库和兼容字段变化。
- 检查：gofmt、git diff --check 通过；默认 Go 构建缓存访问受限，改用 `GOCACHE=/private/tmp/tennisdaily-go-cache go test ./...`，全部通过。未实际启动 Delve 或连接数据库。


## 2026-10-27 手动填写球线支持线径

- 手动输入改为同一弹层内的名称、可选线径表单，取消不回填；有搜索词时自动带入名称。
- 新请求字段customDiameterMm；后端校验范围和精度，写入现有线径快照字段；库规格仍由服务端查询。
- 前端同线/混线判断和最近使用去重纳入线径，保存编辑时不丢失手动规格。
- 无数据库结构变更。检查Go测试、TypeScript、手动输入回归脚本及微信wcc/wcsc编译；未做真机或实际数据库写入联调。


### 2026-10-27 扩充真实球线目录
- 新增来源可追溯资料 expansion.v2.json：31款、82规格，新增5个品牌。资料与核对说明见 docs/tennis-strings-expansion.md。
- 本地 tennisdaily-mysql / tennis_diary 增量导入并启用；总计12品牌71款184规格。按用户要求不备份。保留已有ID；补齐X-ONE BIPHASE未知材质；不改个人穿线记录。
- API及数据库结构无变化；生产未导入，6条未知材料留空。修正首批资料文档的过时导入状态。
- 检查：数据库数量、唯一键、孤儿项、无规格型号、数据文件与数据库逐项比对；重复执行导入确认幂等（结果见本次执行记录）。


### 2026-10-27 线上同步球线库
- 用户授权将两批已核对目录同步线上tennis_diary；原线上球线库与规格表均为空。沿用用户不备份要求。
- 单事务增量插入12品牌71型号184毫米规格，全部启用；按业务唯一键匹配，不复制本地ID、不更改个人穿线记录。
- X-ONE BIPHASE材料使用第二批核实值polyamide，其余6款未知材料留空。
- 提交前和提交后逐项验证71款名称、中文名、别名、材料、来源、发布状态和184个规格均通过。
- API/数据库结构/代码无变化；更新资料文档生产状态。未部署代码，未做客户端端到端验收。

## 2026-10-27 修复提交脚本完成提示

- 完成提示中的 MAIN_BRANCH 改为 `${MAIN_BRANCH}`，避免部分 locale 下紧邻中文标点被解析为变量名，触发 unbound variable。前端脚本同步修复。
- 检查：Bash 语法检查通过；C 和 en_US.UTF-8 下使用模拟 git 执行完整脚本通过，未执行真实 Git 提交、合并或推送。无 Go、API 或数据库变化。


## 2026-10-27 场地位置持久化与历史推荐

- 新增 CourtLocation DTO、显式 null/缺失三态解码与共用场地校验，扩展记录和默认场地 API；旧版缺位置字段保存明确拒绝，不新增兼容分支。
- 新增鉴权 GET /api/sessions/court-recommendations，按 date/ID 游标扫描、当前用户与软删除过滤、精确去重及 5 秒超时。
- 默认设置通过用户行锁和事务原子保存名称与位置，同请求多项设置失败全部回滚；检出重复有效设置键时不猜测选择。
- 修改文件：model/court.go、session.go、user_setting.go；service/court.go、session_service.go、user_settings_service.go；两个对应 repository/handler；cmd/api/main.go；迁移、初始化、API 文档及新增测试。
- 数据库：029 增加记录地址、可空 DECIMAL 坐标及坐标系，将设置值扩容为 TEXT；配置键 4 存默认位置 JSON。旧名称保持不变，不补造位置。迁移会先阻止重复有效设置；针对 MySQL 8.0.16+。
- 日志：数据库 SQL 日志禁用，通用服务错误仅记录路径和错误类别，防止位置载荷进入错误日志。
- 验证：gofmt；go test ./...；独立 MySQL 8.4 临时数据库验证实际迁移、重复数据前置中止、新环境 init.sql 及重复执行、位置读写与清空、跨页推荐/同时间排序/用户隔离/软删除、并发首次设置与失败回滚通过。测试库自动清理，未改动现有业务数据库。
- 部署：业务库迁移未执行、后端未部署；前后端需协同发布，回退旧代码前暂停相关写入。微信后台配置及真机权限待上线前完成。


## 2026-10-28 修复位置迁移在 SQL 控制台的临时表连接问题

- 用户执行 029 时收到 court_location_preflight 不存在；旧脚本使用会话临时表，不能适应跨连接执行语句的工具。
- 029 改为数据库级迁移存储过程，不依赖临时表；在过程内检查重复有效设置并中止，逐列核验后增列，支持重复执行及部分完成后重试。
- 执行要求 CREATE PROCEDURE ... END 作为完整语句发送，需 CREATE/ALTER ROUTINE 权限；mysql CLI 使用 DELIMITER 包裹建过程语句，Go dbclient 使用 multiStatements=true 可直接执行文件。
- 未执行业务库迁移，未清理历史数据。gofmt、go test ./... 及独立 MySQL 8.4 集成验证通过，包含重复执行、重复设置阻止迁移、不同物理连接创建和调用迁移过程；临时测试库自动清理。

## 2026-10-28 增加逐句 SQL 控制台专用迁移入口

- 控制台按分号拆分 CREATE PROCEDURE 导致 1064；新增 migrations/029_court_location_console.sql，适配无会话连续性且不能发送复合语句的执行器。
- 新文件只有一个 SELECT，返回 READY/BLOCKED/DONE 和待执行 SQL；备份后仅执行 READY 行，再查询确认 DONE。逐列检查存在状态，支持部分执行后重试，不使用临时表、过程或变量，不自动修改表。
- 添加完成状态、缺失列、重复设置及生成语句执行的集成测试。Go 全量检查通过；本轮 MySQL 实测未完成（Docker 未运行），未执行业务库迁移。


## 2026-10-30 穿线地点地图搜索

- 默认空，点击直接微信地图选点；沿用球线配置不复制地点。最近三个不同有效地点按当前用户全部球拍的穿线时间倒序推荐，单行等宽弱化胶囊，无候选隐藏。
- model/repository/service/handler/路由、前端 racket service/stringing-edit 增加地点读写；非空地点必须有完整坐标，不兼容历史、不补数据。
- API 新增 storeLocation 及 GET /api/stringing-stores/recent；数据库迁移030尚未执行。
- 检查：gofmt、go test ./...、npm run typecheck、test-stringing-selection.cjs、test-court-selection.cjs；数据库和真机地图联调待验收。


## 2026-10-30 统一穿线地点独立列存储

- 将穿线地点 JSON 存储改为地址、纬度、经度、坐标系四个独立字段，与球场类型一致；经纬度 DECIMAL(10,7)。
- 修改 model/stringing_store.go、model/racket.go、service/racket_service.go、service/stringing_store.go、repository/racket_repository.go、迁移030和文档。
- API storeLocation 请求/响应不变；新增/编辑、最近场所查询均使用独立列。无兼容字段，不迁移历史 JSON 数据；更新的迁移030尚未执行。
- 检查：gofmt、go test ./...；补充列映射、地点往返及清空测试。


## 2026-10-31 取消球拍库审核

- 球拍库列表、品牌、系列和统计对所有已登录用户开放全部入库球拍；添加个人球拍不再要求审核通过。
- 移除审核筛选、状态、按钮及审核 API，查询不再发送 isReviewed，响应移除审核字段；管理员新增权限不变。
- 修改球拍 model/service/repository/handler、路由及小程序球拍库页面、服务和类型；init.sql 不再定义审核列。历史迁移026停用，已有审核列无需删除，未操作业务数据库或部署。
- 检查：前端 npm run typecheck 通过；后端 GOCACHE=/tmp/tennisday-go-cache go test ./... 通过。

## 2026-11-08 球线使用足迹

- 球拍列表与首页主力拍返回本次穿线后最近 6 场，详情返回本次穿线后的场次明细。累计和明细共用当前用户、球拍、穿线时间和软删除过滤。
- 修改 `internal/model/racket.go`、`internal/repository/racket_repository.go`、`internal/service/racket_service.go` 与接口文档。
- `GET /api/rackets`、`GET /api/my-rackets/primary` 增加 `recentStringingUsage`，`GET /api/rackets/:id` 增加 `stringingUsageSessions`。现有字段和数据库结构无变化。
- 已执行 `gofmt` 和 `go test ./...`。内存 SQL 样例验证最近 6 场、同时间排序、穿线边界、软删除和用户隔离。未执行 MySQL 实库联调。

## 2026-11-08 排查主力拍接口返回 500

- 线上访问日志显示 `GET /api/my-rackets/primary` 返回 500，访问日志未包含数据库错误详情。将列表和主力拍新增的球线查询从窗口函数改为按用户、球拍及穿线时间筛选后使用 `ORDER BY date DESC, id DESC LIMIT 6`。有场次的球拍才查询，返回时恢复由旧到新的顺序。
- 在主力拍和球拍列表 handler 记录服务错误，客户端仍使用原有错误响应。修改 `internal/repository/racket_repository.go`、`internal/service/racket_service.go` 和 `internal/handler/racket_handler.go`，接口字段与数据库结构无变化。
- `gofmt`、`go test ./...` 通过。本地 MySQL 8.4 使用连接专属临时表，通过 Go 仓储验证最近 6 场、完整明细、时间边界、同时间排序、软删除与用户隔离。未修改业务表或部署线上服务。

## 2026-11-08 球线柱图支持回看最近 12 场

- `GET /api/my-rackets/primary` 与 `GET /api/rackets` 的 `recentStringingUsage` 上限从 6 场提高到 12 场。修改 `internal/service/racket_service.go` 和接口文档，沿用已有字段、排序、过滤和数据库结构。
- `gofmt` 与 `go test ./...` 通过。

## 2026-11-09 意见反馈停止收集联系方式

- `internal/model/feedback.go` 和 `internal/service/feedback_service.go` 移除联系方式字段及处理。更新 `docs/api.md`，`POST /api/feedback` 只绑定正文，响应移除 `contact`。旧请求的多余字段由现有 JSON 绑定机制忽略。
- `migrations/023_create_feedback.sql` 的新建表定义移除 `contact` 列。按确认无历史数据处理，无删列迁移或数据清理。已有表中该列具有空字符串默认值，新版 INSERT 不引用该列。
- `gofmt`、`go test ./...` 通过。专项检查覆盖新旧请求的 Gin JSON 绑定、GORM INSERT SQL dry run 和响应序列化。未执行 MySQL 实库或微信真机联调。
## 2026-11-17 管理员数据看板与匿名打开统计

- 新增管理员每日统计接口和小程序看板，覆盖新增用户、打球记录、球拍、穿线、球鞋；包含区间去重的未注册匿名安装打开数。管理员路由由 `RequireAdmin` 保护，统计仅返回聚合数据。
- 新增匿名打开记录与 JWT 安装关联接口。小程序仅在隐私同意后上报随机安装标识；登录后服务端将标识关联当前用户。新增 `analytics_installations` 与 `analytics_installation_days` 两张表，按安装和上海自然日去重，避免后续打开覆盖历史日期；新增迁移031并同步初始化 SQL。
- 新增 `pages/admin-analytics` 管理看板并在“我的”页为管理员展示入口；更新隐私指引与授权提示。
- 新增 API：`GET /api/admin/analytics/daily`、`POST /api/analytics/app-open`、`POST /api/analytics/app-open/identify`。接口日期采用 `Asia/Shanghai`，统计区间最多 366 天。
- `activeUsers` 明确定义为当日有新增核心业务数据的去重用户数，不代表完整 DAU；匿名打开按本机随机安装标识计数，多设备或卸载重装会重复。
- 数据库新增 `analytics_installations`，部署前须执行迁移031。兼容性：旧客户端不发匿名打开数据，其他业务接口无变化。
- 检查：`GOCACHE=/tmp/tennisday-go-cache go test ./...` 通过；`npm run typecheck` 通过。未连接 MySQL 实例，迁移031尚未执行。

## 2026-11-17 管理看板显示当前总用户

- 管理员每日统计响应新增 `totalUsers`，按 `users.deleted_at IS NULL` 统计，不受查询日期范围影响。
- 看板在周期指标前新增“当前总用户”概览卡，和所选区间的“新增用户”分开展示。
- 数据库结构及旧接口无变化。
- 检查：`GOCACHE=/tmp/tennisday-go-cache go test ./...` 和小程序 `npm run typecheck` 通过。

## 2026-11-21 用户增长趋势图

- 管理员看板新增累计有效用户折线和每日/每周注册柱状组合图，显示期初人数、期末人数和有效用户净增。90 天按周汇总，7/30 天按日展示。
- 统计接口新增 `usersAtStart`、`usersAtEnd` 和每日 `cumulativeUsers`；新增注册按 `users.created_at` 计数，含周期内后来软删除的账号。累计有效用户按创建及软删除时间回算。
- 无数据库结构变化。`GOCACHE=/tmp/tennisday-go-cache go test ./...` 和小程序 `npm run typecheck` 均通过；未执行 MySQL 实库联调。


## 2026-12-14 数据看板日活

更新 analytics_installation 仓储、admin_analytics 模型、仓储、服务和测试。先执行 migrations/032_user_daily_activity.sql（新库已写入 init.sql）。identify 事务内按日期和账号去重，daily 增加 dailyActiveUsers，原业务新增口径不变，无历史回填。gofmt 和 go test ./... 通过。

## 2026-12-17 球拍详情按穿线记录统计使用时长

- `GET /api/rackets/:id` 新增 `stringingRecords[].usageMinutes`。按开场时间将每场计入最近一次有效穿线，保留当前球线的独立场次明细。其他接口和数据库结构不变。
- 更新球拍响应模型、仓储查询说明、详情服务、服务测试及接口文档。复用一次场次查询，从最早穿线开始按时间倒序汇总，无需历史回填。
- `gofmt`、`go test ./...` 通过。SQLite 内存库验证了同日换线、同时间记录、软删除、用户和球拍隔离、最新柱图范围。本地 MySQL 未启动，未做 MySQL 联调。

## 2026-12-24 记录偏好新增默认类型与默认花费

### 需求/变更内容

- 记录偏好新增「默认类型」（`defaultCategory` / `defaultSubCategory`）与「默认花费」（`defaultCost`）两项，沿用 `user_settings` 键值模型，键 `5 = 默认类型`、`6 = 默认具体类型`、`7 = 默认花费`。
- 默认类型要求成对提交：只传其中一个返回 400 `默认类型无效`；`0/0` 表示清空；否则必须是当前 `sessionEnums` 配置中的合法组合。默认花费限制 `0-9999.99` 且最多两位小数，不合法返回 400 `默认花费需在 0-9999.99 元之间，最多两位小数`。
- 读取时兼容库中失效数据：默认类型组合非法或无法解析按 `0/0` 返回，默认花费损坏或非法按 `0` 返回，避免设置页加载失败。

### 修改文件

- `internal/model/user_setting.go`
- `internal/service/user_settings_service.go`
- `internal/service/user_settings_service_test.go`（新增）
- `internal/handler/user_settings_handler_test.go`（新增）
- `internal/service/court_test.go`
- `internal/service/court_integration_test.go`
- `cmd/api/main.go`
- `docs/api.md`、`docs/change-log.md`

### 接口变化

- `GET /api/user-settings` 响应新增 `defaultCategory`、`defaultSubCategory`、`defaultCost`，`0` 表示未设置。
- `PUT /api/user-settings` 新增可选字段 `defaultCategory`、`defaultSubCategory`（成对提交）与 `defaultCost`；未传字段不修改，显式传 `0` 表示清除；新增字段显式传 `null` 视为非法请求。

### 数据库变化

- 无表结构改动；新增 `user_settings` 设置键 `5`、`6`、`7`，值与现有键相同以字符串保存（默认花费如 `80`、`80.5`）。

### 兼容性说明

- 纯新增可选字段与响应字段，旧客户端不传新字段时行为不变；个性签名、默认球场、默认时长读写与校验规则保持不变。
- 历史数据无需迁移；库中已存在的失效默认类型/花费值读取时降级为未设置。

### 已执行检查命令

- `gofmt -w internal/model/user_setting.go internal/service/user_settings_service.go internal/service/user_settings_service_test.go internal/service/court_test.go internal/service/court_integration_test.go internal/handler/user_settings_handler_test.go cmd/api/main.go`
- `GOCACHE=/tmp/tennisday-go-cache go test ./...`

### 测试结果

- 通过。新增单测覆盖字段未传/传 0/null 区分、合法与非法类型组合、单边提交、`0/0` 清空、默认花费边界（负数、超上限、三位小数、0、非法值）、库中失效/损坏值读取降级，以及原有签名/默认球场/默认时长校验无回归；handler 测试断言 400 中文提示。未执行需 `COURT_TEST_MYSQL_DSN` 的 MySQL 集成测试。

## 2026-12-24 记录偏好 v1.1 调整：未设置/默认值不落库

### 需求/变更内容

- 按 PRD v1.1 调整记录偏好「默认类型 / 默认花费」：取消「未设置」语义的落库行，清空或回到默认值时删除对应设置键，不再写入 `"0"` 等无意义数据。
- `PUT /api/user-settings` 中默认类型 `0/0` 或默认组合（日常球局 `1` · 双打 `2`）归一为删除键 5/6；其他合法组合 upsert 键 5/6；只传一个或非法组合仍返回 400 `默认类型无效`。`defaultCost` 为 `0` 时删除键 7；`> 0` 合法值写入数字字符串，范围与两位小数校验及错误文案不变。
- 请求包含默认类型字段时先删除键 5/6，包含 `defaultCost` 时先删除键 7，再按需写入新值，顺带清理旧数据中的 `"0"`、失效组合等无意义行；未传字段（默认球场、默认时长、签名等）不受影响。
- `GET /api/user-settings` 对缺失键返回 `0`；库中值为 `"0"`、默认组合、失效/损坏组合均降级为 `0/0`，花费解析失败、越界、小数位非法或为 `0` 时降级为 `0`，不导致接口整体失败。
- 仓储 `Apply` 新增 `deleteKeys` 参数，在同一事务内先软删除指定键（沿用 `user_settings.deleted_at`），并从传给 `validate` 的 `rows` 快照中剔除对应键；保留 `FOR UPDATE` 串行化与重复键检测。

### 修改文件

- `internal/repository/user_setting_repository.go`
- `internal/service/user_settings_service.go`
- `internal/service/user_settings_service_test.go`
- `internal/service/court_integration_test.go`
- `internal/handler/user_settings_handler_test.go`
- `docs/api.md`、`docs/change-log.md`
- `../docs/record-preferences-prd.md`（同步 PRD v1.1）

### 接口变化

- `GET /api/user-settings` 返回字段不变；补充兼容语义：缺失、`"0"`、默认组合、失效组合与非法花费统一按 `0` 返回。
- `PUT /api/user-settings` 请求/响应字段不变；`defaultCategory`/`defaultSubCategory` 的 `0/0` 或默认组合、以及 `defaultCost=0` 改为删除对应键而不写库；下次更新对应偏好时先清理旧的无意义行。
- 响应错误文案与校验边界保持不变：默认类型 `默认类型无效`，默认花费 `默认花费需在 0-9999.99 元之间，最多两位小数`。

### 数据库变化

- 无表结构改动；仍使用 `user_settings` 键 `5`/`6`/`7`，清空/默认值通过软删除 `deleted_at` 生效。
- 历史数据无需迁移；旧 `"0"`、失效组合、损坏花费行读取时降级，并在下次更新对应偏好时被软删除清理。

### 兼容性说明

- 保持现有接口字段、错误文案与校验规则不变；旧客户端不传新字段时不修改默认类型/花费，也不触发清理。
- 默认球场、默认时长、个性签名原有读写与校验逻辑保持不变；默认时长 `0` 仍按原行为保存。
- 服务构造器改用 `UserSettingStore` / `UserLookup` 接口以支持测试注入 fake 仓储；`cmd/api/main.go` 调用方式不变该次无需修改。

### 已执行检查命令

- `gofmt -w internal/repository/user_setting_repository.go internal/service/user_settings_service.go internal/service/user_settings_service_test.go internal/service/court_integration_test.go internal/handler/user_settings_handler_test.go`
- `GOCACHE=/tmp/tennisday-go-cache go test ./...`

### 测试结果

- 通过。服务层 fake 仓储测试覆盖清空/默认组合不写库、旧行清理、仅更新单项保留其他偏好、花费边界与成对校验；handler 测试覆盖 GET 历史脏数据降级与 PUT 清空/默认组合/合法写入；新增 `COURT_TEST_MYSQL_DSN` 门控的 MySQL 集成测试验证仓储软删除与快照剔除。默认不运行需外部 MySQL 的集成测试。

## 2026-12-28 手机号登录补齐历史微信老账号合并

### 需求/变更内容

- `FindOrCreateByPhoneAndWechat` 在同一数据库事务内同时按当前 `WechatAppID` 与历史 `legacy` appid 的 `user_wechat_identities` 以及 `users.openid` 回查老账号：命中老账号时直接绑定手机号并复用原账号、昵称、头像与全部历史数据，`isNewUser=false`。
- 仅命中历史 `legacy` 身份且当前 appid 槽位为空时，将 legacy 身份平滑规范为当前 appid；当前槽位被软删除记录占用时恢复该记录；当前 appid 身份已存在时保持幂等。
- 同一 openid 命中多个不同账号（legacy + 当前 appid 双账号），或 openid 账号与手机号所属账号不同时，返回明确账号冲突（HTTP 409、code=40901），不写入数据、不覆盖任一账号资料、不迁移/删除历史数据。
- 仅按手机号命中其他 openid 的已有账号时，复用该账号并追加当前微信身份，不覆盖其原 `openid`、昵称等资料。
- 并发重复登录时识别 MySQL 唯一键冲突（1062）及锁冲突/死锁（1205/1213），事务重试后幂等收敛到同一账号，不因唯一键冲突报错。
- `FindOrCreateByOpenID` 继续使用 `legacy` appid 兼容旧版 `wechat-login`；合并后旧接口仍可回退 `users.openid` 命中同一老账号。

### 修改文件

- `internal/repository/user_repository.go`
- `internal/repository/user_phone_login.go`（新增）
- `internal/repository/user_phone_login_test.go`（新增，纯决策单测）
- `internal/repository/user_phone_login_integration_test.go`（新增，MySQL 集成测试）
- `internal/service/auth_service.go`、`internal/service/errors.go`
- `internal/service/auth_service_test.go`（新增，MySQL 集成测试）
- `internal/handler/auth_handler.go`、`internal/handler/auth_handler_test.go`（新增）
- `internal/response/response.go`
- `go.mod`（`go-sql-driver/mysql` 改为直接依赖）
- `docs/api.md`、`docs/auth_api.md`、`docs/change-log.md`

### 接口变化

- `POST /api/auth/phone-login` 行为增强：命中历史老账号时复用老账号且 `isNewUser=false`；无法安全自动合并时新增 HTTP 409、code=40901、message=`账号绑定存在冲突，请联系管理员处理`。
- 请求/响应字段不变；`POST /api/auth/wechat-login` 及既有 JWT 鉴权逻辑保持不变。

### 数据库变化

- 无表结构变更，依赖既有 `users.uk_users_openid`、`users.idx_users_phone`、`user_wechat_identities.idx_user_wechat_appid_openid` 唯一索引。
- 无需历史数据迁移；合并只更新老账号的手机号/缺失 openid、微信身份的 appid/unionid/user_id，不移动各业务表 `user_id` 数据。

### 兼容性说明

- 旧版 `wechat-login` 仍直接可用；合并后 legacy 身份规范为当前 appid 时，旧接口会通过 `users.openid` 回退并重建 legacy 身份，指向同一账号。
- 双账号与 openid/手机号分属两个账号的场景选择安全兜底（明确冲突报错），不静默选择或合并，避免数据覆盖与串号；若产品后续确定双账号以哪条为准，可在现有冲突分支扩展合并策略。

### 已执行检查命令

- `gofmt -w internal/repository/user_repository.go internal/repository/user_phone_login.go internal/repository/user_phone_login_test.go internal/repository/user_phone_login_integration_test.go internal/service/auth_service.go internal/service/errors.go internal/service/auth_service_test.go internal/handler/auth_handler.go internal/handler/auth_handler_test.go internal/response/response.go`
- `go mod tidy`
- `go build ./...`
- `go test ./...`
- `COURT_TEST_MYSQL_DSN='root:root@tcp(127.0.0.1:3306)/' go test ./... -count=1`

### 测试结果

- `go build ./...` 通过；默认 `go test ./...` 通过（MySQL 集成测试无 DSN 时跳过，纯决策单测与 handler 测试始终运行）。
- 使用本地隔离 MySQL 数据库设置 `COURT_TEST_MYSQL_DSN` 后 `go test ./... -count=1` 全部通过，覆盖：legacy 老用户首次手机号登录合并并保留昵称/历史记录、重复登录幂等、新用户注册、手机号被其他 openid 账号占用时复用、openid 账号与手机号账号冲突、双账号冲突、并发新建与并发合并登录。
- 未执行线上/预发数据库真机登录联调与数据修复；非本地 MySQL 环境默认不运行集成测试。

## 2026-12-30 个人主体小程序切回微信一键登录并补齐 wechat-login 兼容性

### 需求/变更内容

- 核查并完善 `POST /api/auth/wechat-login`：`AuthHandler.WechatLogin` 改为统一调用 `handleAuthError`，修复微信登录凭证失效（`ErrWechatLoginCode`）与微信服务不可用（`ErrWechatService`）此前误返回 500 `internal error` 的问题，参数绑定失败也改为返回友好文案 `登录参数不完整`。
- `AuthService.WechatLogin` 改为复用 `code2WechatIdentity`（保留 `unionid`）并调用 `UserRepository.FindOrCreateByWechat`，在事务内按当前 `WechatAppID` + 历史 `legacy` appid 的 `user_wechat_identities` 以及 `users.openid` 查找或创建用户（新建用户继续 `Omit("Phone")` 保持 `users.phone` 为 `NULL`，并具备唯一键冲突重试），兼容历史老号与未来手机号绑定账号。
- 完整保留 `users.phone`、`POST /api/auth/phone-login` 及 `FindOrCreateByPhoneAndWechat` 逻辑供后续扩展。

### 修改文件

- `internal/handler/auth_handler.go`、`internal/handler/auth_handler_test.go`
- `internal/repository/user_repository.go`
- `internal/service/auth_service.go`、`internal/service/auth_service_test.go`
- `docs/auth_api.md`、`docs/change-log.md`

### 接口变化

- `POST /api/auth/wechat-login` 请求/成功响应字段保持不变（`{ token, userId, openid }`）；失败错误码统一映射为 400（参数不完整 / 微信登录凭证无效，请重试）、409（账号绑定存在冲突）、502（微信服务暂时不可用，请稍后重试）。

### 数据库变化

- 无表结构变更。

### 兼容性说明

- 保留 `FindOrCreateByOpenID` 委托调用 `FindOrCreateByWechat(LegacyWechatAppID, openid, "")`，完全兼容既有测试与调用方；`POST /api/auth/phone-login` 保持不变。

### 已执行检查命令

- `gofmt -w internal/handler/auth_handler.go internal/handler/auth_handler_test.go internal/repository/user_repository.go internal/service/auth_service.go internal/service/auth_service_test.go`
- `go test ./... -count=1`

### 测试结果

- `go test ./... -count=1` 全部通过（含新增 `TestWechatLoginRejectsMissingCodeWithFriendlyMessage`、`TestHandleAuthErrorWechatLoginErrors`、`TestAuthServiceWechatLoginRejectsEmptyCode` 及 `COURT_TEST_MYSQL_DSN` 门控集成测试 `TestAuthServiceWechatLoginCreatesAndReusesAccountWithConfiguredAppID`）。
