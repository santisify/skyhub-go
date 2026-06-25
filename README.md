当前项目为vue+go重构的毕业设计，只是为了练手go。当然，你也可以参考我的代码学习go。
## 开发环境

首先要保证自己有*Bun* 和 *Go* 环境，这里就不多赘述了

```shell
go version # go环境检查

# bun 也可以换为npm,yarn等包管理器
bun --version # bun环境检查
```
mysql和redis自行安装

接下来就是运行

前端：
```shell
cd skyhub-front

bun install

bun dev
```

后端：

首先修改后端配置文件`/skyhub-backend/config.yaml`

```shell
cd skyhub-backend

go mod tidy

go run .
```
若未修改端口，前端路径为 `http://localhost:3000`,后端路径为 `http://localhost:8080`
后端swagger接口文档路径为 `http://localhost:8080/swagger/index.html`