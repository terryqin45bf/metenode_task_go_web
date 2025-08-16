package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var TokentKey string = "your_secret_key"

func main() {

	dsn := "root:123456@tcp(127.0.0.1:3306)/gorm?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&User{}, &Post{}, &Comment{}, &Log{})

	router := gin.Default()

	//注册
	router.POST("/register", func(c *gin.Context) {
		Register(db, c)
	})

	//登录
	router.POST("/login", func(c *gin.Context) {
		Login(db, c)
	})

	//需要鉴权的方法
	authGroup := router.Group("/auth")
	//使用鉴权中间件
	authGroup.Use(authMiddleware(db))

	//创建文章
	authGroup.POST("/createArticle", func(c *gin.Context) {
		var post Post

		if err := c.ShouldBind(&post); err != nil {
			returnError(err.Error(), http.StatusBadRequest, db, c)
			return
		}

		db.Debug().Create(&post)
		c.JSON(200, "success")
	})

	//更新文章
	authGroup.POST("/updateArticle", func(c *gin.Context) {
		var post Post

		if err := c.ShouldBind(&post); err != nil {
			returnError(err.Error(), http.StatusBadRequest, db, c)
			return
		}

		if post.ID == 0 {
			returnError("id required", http.StatusBadRequest, db, c)
			return
		}

		userId := getUserIdFromJwt(db, c)
		if userId == 0 {
			returnError("token invalid info", http.StatusBadRequest, db, c)
			return
		}

		//获取老的文章信息
		oldPost := Post{}
		db.Debug().Model(&Post{}).Where("ID=?", post.ID).First(&oldPost)
		if oldPost.ID == 0 {
			returnError("文章不存在", http.StatusBadRequest, db, c)
			return
		}

		//校验是不是文章作者本人
		if oldPost.UserID != userId {
			returnError("你不是文章作者，无法更新此文章", http.StatusBadRequest, db, c)
			return
		}

		oldPost.Title = post.Title
		oldPost.Content = post.Content
		oldPost.UpdatedAt = time.Now()

		db.Debug().Save(&oldPost)

		c.JSON(200, "success")
	})

	//删除文章
	authGroup.POST("/deleteArticle", func(c *gin.Context) {
		var post Post
		if err := c.ShouldBind(&post); err != nil {
			returnError(err.Error(), http.StatusBadRequest, db, c)
			return
		}

		if post.ID == 0 {
			returnError("id required", http.StatusBadRequest, db, c)
			return
		}

		userId := getUserIdFromJwt(db, c)
		if userId == 0 {
			returnError("token invalid info", http.StatusBadRequest, db, c)
			return
		}

		//获取老的文章信息
		oldPost := Post{}
		db.Debug().Model(&Post{}).Where("ID=?", post.ID).First(&oldPost)
		if oldPost.ID == 0 {
			returnError("文章不存在", http.StatusBadRequest, db, c)
			return
		}

		//校验是不是文章作者本人
		if oldPost.UserID != userId {
			returnError("你不是文章作者，无法删除此文章", http.StatusBadRequest, db, c)
			return
		}

		//删除
		db.Debug().Delete(&post)

		c.JSON(200, "success")
	})

	//创建评论
	authGroup.POST("/createComment", func(c *gin.Context) {
		comment := Comment{}
		if err := c.ShouldBind(&comment); err != nil {
			returnError(err.Error(), http.StatusBadRequest, db, c)
			return
		}

		if comment.PostID == 0 || comment.Content == "" {
			returnError("参数为空", http.StatusBadRequest, db, c)
			return
		}

		userId := getUserIdFromJwt(db, c)
		if userId == 0 {
			returnError("token invalid info", http.StatusBadRequest, db, c)
			return
		}

		//获取老的文章信息
		oldPost := Post{}
		db.Debug().Model(&Post{}).Where("ID=?", comment.PostID).First(&oldPost)
		if oldPost.ID == 0 {
			returnError("文章不存在", http.StatusBadRequest, db, c)
			return
		}

		comment.UserID = oldPost.UserID

		//插入评论
		db.Debug().Create(&comment)

		c.JSON(200, "success")
	})

	//下面是不需要鉴权的方法

	//获取文章列表
	router.GET("/articleList", func(c *gin.Context) {
		postList := []Post{}
		db.Debug().Model(&Post{}).Find(&postList)
		c.JSON(200, gin.H{"result": postList})
	})

	//获取单个文章详情
	router.POST("/articleDetail", func(c *gin.Context) {
		post := Post{}
		if err := c.ShouldBind(&post); err != nil {
			returnError(err.Error(), http.StatusBadRequest, db, c)
		}
		if post.ID == 0 {
			returnError("请传入文章ID", http.StatusBadRequest, db, c)
		}

		db.Debug().Model(&Post{}).Where("ID=?", post.ID).First(&post)
		c.JSON(200, gin.H{"result": post})
	})

	//获取某篇文章的所有评论
	router.POST("/commentList", func(c *gin.Context) {
		comment := Comment{}
		if err := c.ShouldBind(&comment); err != nil {
			returnError(err.Error(), http.StatusBadRequest, db, c)
		}
		if comment.PostID == 0 {
			returnError("请传入文章ID", http.StatusBadRequest, db, c)
		}

		commentList := []Comment{}
		db.Debug().Model(&Comment{}).Where("post_id=?", comment.PostID).Find(&commentList)
		c.JSON(200, gin.H{"result": commentList})
	})

	router.Run(":8080") // 监听并在 0.0.0.0:8080 上启动服务
}

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
	Email    string `gorm:"unique;not null"`
}

type Post struct {
	gorm.Model
	Title   string `gorm:"not null"`
	Content string `gorm:"not null"`
	UserID  uint
	User    User
}

type Comment struct {
	gorm.Model
	Content string `gorm:"not null"`
	UserID  uint
	User    User
	PostID  uint
	Post    Post
}

type Log struct {
	gorm.Model
	Message string
}

// 返回错误信息时记录日志
func returnError(msg string, errCode int, db *gorm.DB, c *gin.Context) {
	log := Log{}
	log.Message = msg
	db.Debug().Create(&log)

	c.JSON(errCode, gin.H{"error": msg})
}

// 获取登录的用户信息
func getUserIdFromJwt(db *gorm.DB, c *gin.Context) uint {
	// 从 context 中获取 claims
	claims, exists := c.Get("claims")
	if !exists {
		returnError("Failed to get user claims", http.StatusBadRequest, db, c)
		return 0
	}

	// 类型断言
	userClaims := claims.(jwt.MapClaims)
	userID := userClaims["id"].(float64) // 注意 JSON 数字会被解析为 float64

	return uint(userID)
}

// 用户注册
func Register(db *gorm.DB, c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		returnError(err.Error(), http.StatusBadRequest, db, c)
		return
	}

	//校验用户名是否存在
	var storedUser User = User{}
	db.Debug().Where("username = ?", user.Username).First(&storedUser)

	if storedUser.Username != "" {
		returnError("userName exist", http.StatusBadRequest, db, c)
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		returnError("Failed to hash password", http.StatusBadRequest, db, c)
		return
	}
	user.Password = string(hashedPassword)

	//创建用户
	if err := db.Create(&user).Error; err != nil {
		returnError("Failed to create user", http.StatusBadRequest, db, c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

// 用户登录
func Login(db *gorm.DB, c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		returnError(err.Error(), http.StatusBadRequest, db, c)
		return
	}

	var storedUser User
	if err := db.Where("username = ?", user.Username).First(&storedUser).Error; err != nil {
		returnError("Invalid username or password", http.StatusBadRequest, db, c)
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(user.Password)); err != nil {
		returnError("Invalid username or password", http.StatusBadRequest, db, c)
		return
	}

	// 生成 JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       storedUser.ID,
		"username": storedUser.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(TokentKey))
	if err != nil {
		returnError("Failed to generate token", http.StatusBadRequest, db, c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"token": tokenString})
}

// token验证中间件
func authMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("token")

		//header没传token时
		if tokenString == "" {
			returnError("token header is required", http.StatusBadRequest, db, c)
			c.Abort()
			return
		}

		// 解析和验证 token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 验证签名方法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(TokentKey), nil
		})

		//判断token是否验证成功
		if err != nil {
			returnError("Invalid token:", http.StatusBadRequest, db, c)
			c.Abort()
			return
		}

		// 检查 token 是否有效
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// 将 claims 存入 context 以便后续使用
			c.Set("claims", claims)
			c.Next()
		} else {
			returnError("Invalid token", http.StatusBadRequest, db, c)
			c.Abort()
			return
		}
	}
}
