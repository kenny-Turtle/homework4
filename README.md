# homework4 个人博客系统后端 README

技术栈

- 编程语言：Go 1.20+

- Web 框架：Gin

- ORM 框架：GORM

- 数据库：SQLite

- 用户认证：JWT

- 密码加密：bcrypt


# 初始化模块（若未初始化）
go mod init blog

# 安装所有依赖
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/sqlite
go get golang.org/x/crypto/bcrypt
go get github.com/golang-jwt/jwt/v4

# 启动项目

依赖安装完成后，执行以下命令启动服务：

go run main.go

访问http://localhost:8080/，即可查看博客后端运行成功。

# 接口测试说明

- 后端接口测试：GET (http://localhost:8080)
  
  响应体：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": "博客后端运行成功"
  }
  ```

  - 用户注册接口：POST (http://localhost:8080/register)

    请求体：
    ```json
    {
      "username": "kenny",
      "password": "123456",
      "email": "kenny@qq.com"
    }
    ```
    响应体：
    ```json
    {
      "code": 200,
      "message": "success",
      "data": "注册成功"
    }
    ```

  - 用户登录接口：POST (http://localhost:8080/login)

    请求体：
    ```json
    {
      "username": "kenny",
      "password": "123456"
    }
    ```
    响应体：
    ```json
    {
      "code": 200,
      "message": "success",
      "data": "登录成功，token已生成:eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ1NzA3MjksImlkIjoxLCJ1c2VybmFtZSI6Imtlbm55In0.rWeriC85w2UAGeqeFUkQ15bTu-g1X2djkZzLaNOjRJU"
    }
    ```

  - 中间件测试接口：GET (http://localhost:8080/auth/test)

    请求头：Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ1NzA3MjksImlkIjoxLCJ1c2VybmFtZSI6Imtlbm55In0.rWeriC85w2UAGeqeFUkQ15bTu-g1X2djkZzLaNOjRJU
    
    响应体：
    ```json
    {
      "code": 200,
      "msg": "验证成功，你已登录",
      "user_id": 1,
      "username": "kenny"
    }
    ```


  - 创建文章接口：POST (http://localhost:8080/auth/post)

    请求头：Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ1NzA3MjksImlkIjoxLCJ1c2VybmFtZSI6Imtlbm55In0.rWeriC85w2UAGeqeFUkQ15bTu-g1X2djkZzLaNOjRJU
    
    请求体：
    ```json
    {
      "title": "Kenny的第一篇博客",
      "content": "这是使用 Go + Gin + GORM 写的博客文章内容"
    }
    ```
    响应体：
    ```json
    {
      "code": 200,
      "msg": "创建成功",
      "data": "创建文章成功"
    }
    ```


  - 修改文章接口：PUT (http://localhost:8080/auth/post/1)

    请求头：Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ1NzA3MjksImlkIjoxLCJ1c2VybmFtZSI6Imtlbm55In0.rWeriC85w2UAGeqeFUkQ15bTu-g1X2djkZzLaNOjRJU
    
    请求体：
    ```json
    {
      "title": "kenny修改后的标题",
      "content": "kenny修改后的内容"
    }
    ```
    响应体：
    ```json
    {
      "code": 200,
      "msg": "修改成功",
      "data": "修改文章成功"
    }
    ```


  - 删除文章接口：DELETE (http://localhost:8080/auth/post/1)

    请求头：Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ1NzA3MjksImlkIjoxLCJ1c2VybmFtZSI6Imtlbm55In0.rWeriC85w2UAGeqeFUkQ15bTu-g1X2djkZzLaNOjRJU
    

    响应体：
    ```json
    {
      "code": 200,
      "msg": "删除成功",
      "data": "删除文章成功"
    }
    ```


  - 获取文章列表接口：GET (http://localhost:8080/api/posts)


    响应体：
    ```json
    {
       "code": 200,
        "message": "success",
        "data": [
            {
                "ID": 2,
                "CreatedAt": "2026-03-26T08:26:04.525605+08:00",
                "UpdatedAt": "2026-03-26T08:26:04.525605+08:00",
                "DeletedAt": null,
                "title": "Kenny的第二篇博客",
                "content": "这是使用 Go + Gin + GORM 写的博客文章内容",
                "user_id": 1
            }
        ]
    }
    ```


  - 获取文章详情接口：GET (http://localhost:8080/api/posts/2)


    响应体：
    ```json
    {
       "code": 200,
        "message": "success",
        "data": {
            "ID": 2,
            "CreatedAt": "2026-03-26T08:26:04.525605+08:00",
            "UpdatedAt": "2026-03-26T08:26:04.525605+08:00",
            "DeletedAt": null,
            "title": "Kenny的第二篇博客",
            "content": "这是使用 Go + Gin + GORM 写的博客文章内容",
            "user_id": 1
        }
    }
    ```


  - 发布评论接口：POST (http://localhost:8080/auth/comment)

    请求头：Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzQ1NzA3MjksImlkIjoxLCJ1c2VybmFtZSI6Imtlbm55In0.rWeriC85w2UAGeqeFUkQ15bTu-g1X2djkZzLaNOjRJU
    
    请求体：
    ```json
    {
      "content": "我是评论",
      "post_id": 2
    }
    ```
    响应体：
    ```json
    {
      "code": 200,
      "message": "success",
      "data": {
        "ID": 1,
        "CreatedAt": "2026-03-26T08:32:58.271029+08:00",
        "UpdatedAt": "2026-03-26T08:32:58.271029+08:00",
        "DeletedAt": null,
        "content": "我是评论",
        "user_id": 1,
        "post_id": 2
      }
    }
    ```


  - 获取某文章的评论接口：GET (http://localhost:8080/api/post/comments/2)


    响应体：
    ```json
    {
      "code": 200,
      "message": "success",
      "data": {
        "ID": 1,
        "CreatedAt": "2026-03-26T08:32:58.271029+08:00",
        "UpdatedAt": "2026-03-26T08:32:58.271029+08:00",
        "DeletedAt": null,
        "content": "我是评论",
        "user_id": 1,
        "post_id": 2
      }
    }
    ```
