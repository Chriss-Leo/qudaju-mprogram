# 素材与授权

## 运行时素材

| 目录 | 用途 |
| --- | --- |
| src/static/brand | 局社橙色透明字标，米白与蓝色装饰各一版 |
| src/static/entry/city-walk.jpg | 首页摄影底图 |
| src/static/entry/fonts | 资源圆体Bold标题子集、OFL许可证 |
| src/static/entry/icons | 五个固定导航SVG及授权说明 |
| src/static/groups | 三组三图条示例摄影 |
| src/static/group-detail | 独立活动照片与4位虚构报名头像，用于1–3图网格与头像堆叠；来源见manifest.json |
| src/static/posterwall | 旧交易页及部分新组局详情复用的示例摄影 |
| src/static/profile-a | A方案独立透明票券、个人头像、局主头像及桌游详情主图；生成记录见manifest.json |
| src/static/ui-icons | 主题生成的Phosphor功能图标及身份卡曲线接缝SVG |

首页、组局、旧服务及A方案人物与活动图均为AI生成的虚构示例素材；不代表真实用户、真实活动、实拍或真实参与记录。正式运营素材需单独确认授权。

A方案运行时素材为独立生成的资产，不是从批准的整页UI图裁切。`src/static/profile-a/manifest.json`记录各资产的提示词、尺寸、格式、透明性与生成来源；票券PNG保留透明背景，不含等级、徽章或获得权益的含义。个人与局主头像为虚构人物，桌游主图为虚构活动场景。

方形组合标志使用 [576 像素透明版](brand/jushe/logo-576.png)。字标已缩小 10%，图形比例不变。圆形裁切场景使用[无字头像](brand/jushe/avatar-576.png)。

2026-10-14的新资产来自独立照片条和独立头像联系表的素材提取与压缩，不从整页设计图裁切UI。照片网格、标题、费用、头像布局均为真实组件。已有桌游独立主图继续用作详情封面。

## 字体

[Resource Han Rounded](https://github.com/CyanoHao/Resource-Han-Rounded/releases/tag/v0.990)，CN Bold子集，SIL OFL1.1。许可证保留在字体目录。脚本同时生成WOFF2和base64 TypeScript供uni.loadFontFace使用。

## 图标

聊天关闭提示使用Phosphor的lock-key-fill实心带钥匙孔锁图标，通过主题脚本生成lock各色调SVG，不手改图标颜色。消息邀请底部说明复用同系列info信息图标。

导航及A方案功能图标来自[Phosphor](https://github.com/phosphor-icons/core)，MIT；保留其授权说明，旧页面仍有uni-ui图标。`scripts/generate-theme.mjs`从主题配置生成五个导航SVG的颜色，以及功能图标的蓝/灰蓝/近黑版本。身份卡曲线接缝为同脚本生成的项目自有SVG，白色填充同样读取主题；这些生成文件不可手改。

2026-10-14 报名与聊天页面复用既有独立照片、虚构头像与 Phosphor 图标，未新增整页截图底图。功能图标增加脚本生成的 `check` 及 `white` 色调，供邀请页白色 X / 勾使用；白色色值读取主题的 `accentForeground`。

## 局社品牌

首页和登录页分别使用 `src/static/brand/jushe-wordmark-ivory.png` 和 `jushe-wordmark-blue.png`，标语为「有趣的人，自成一局」。[品牌源文件和导出说明](brand/jushe/README.md)保存在文档目录。

## 非运行时参考

`docs/design/card-layout-comparison.png`中B是已选卡片结构；三张旧详情概念图为历史参考，不是当前实现依据。`.impeccable/mocks/A-profile-detail.png`是用户批准的我的与组局详情参考，实际页面使用独立素材和真实组件，并保留原首页与导航；合同见同目录的 `a-contract.md`。`docs/brand/miniapp-icon.png`使用局社四人图形，适配圆形裁切。平台后台尚需单独更新。

旧候选图、提示词和大原图已可恢复归档，见清理记录。不把设计稿当作页面静态资源。

`docs/design/review-20261014/` 为本次批准的报名与聊天参考稿；`local-tests/flows-20261014/` 为实现后 320/393/1200px 页面截图，包含成员、邀请、消息、聊天、关闭历史、报名记录、发起管理与申请页。参考稿只指导真实组件实现，验证截图也不代表真实用户、IM 或交易已接通；两类文件均不打包为运行时素材。
