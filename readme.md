
# 项目初始化语句：go mod init go_task4_web


# 安装依赖
1. go get -u gorm.io/gorm
2. go get -u gorm.io/driver/mysql
3. go get -u gorm.io/driver/sqlite
4. go get -u github.com/gin-gonic/gin
5. go get -u github.com/dgrijalva/jwt-go


# 接口地址：
1. 注册用户：http://localhost:8080/register
2. 登录：http://localhost:8080/login
3. 创建文章：http://localhost:8080/auth/createArtic
4. 更新文章：http://localhost:8080/auth/updateArticle
5. 删除文章: http://localhost:8080/auth/deleteArticle
6. 获取文章列表：http://localhost:8080/articleList
7. 获取文章详情：http://localhost:8080/articleDetail
8. 创建评论：http://localhost:8080/auth/createComment
9. 评论列表：http://localhost:8080/commentList


# jwt token请求方式：
header请求头里传token，header参数名:token

