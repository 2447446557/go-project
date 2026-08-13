# ant
### Baiqing mqtt broker

### 代码说明

- cmd ：ant 可执行文件
- comqtt ：第三方 mqtt broker 包
- server ：ant 定制化 broker 服务
- conf.yml.sample  ：配置文件模版
- main.go ：入口文件

### 开发说明



### 构建说明
```shell

make web

make ant

```


### 使用说明

#### 查看版本
```shell
ant version
```


#### 运行服务
```shell
ant serve --conf=conf.yml
```