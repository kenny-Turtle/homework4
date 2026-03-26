package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB
var err error

var jwtSecret = []byte("my_blog_secret_2026")

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"` // 用户名唯一
	Password string `gorm:"not null" json:"password"`        // 密码
	Email    string `gorm:"unique;not null" json:"email"`    // 邮箱唯一
}
type Post struct {
	gorm.Model
	Title   string `gorm:"not null" json:"title"`
	Content string `gorm:"not null" json:"content"`
	UserID  uint   `json:"user_id"` // 关联作者ID
	User    User   `json:"-"`       // 文章作者
}
type Comment struct {
	gorm.Model
	Content string `gorm:"not null" json:"content"`
	UserID  uint   `json:"user_id"` // 评论人ID
	PostID  uint   `json:"post_id"` // 所属文章ID
	User    User   `json:"-"`
	Post    Post   `json:"-"`
}

// 一些接口的请求体
type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// JWT 中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			Error(c, http.StatusUnauthorized, "未授权")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			Error(c, http.StatusUnauthorized, "格式错误")
			c.Abort()
			return
		}
		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			Error(c, http.StatusUnauthorized, "token无效")
			c.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if ok {
			c.Set("userId", uint(claims["id"].(float64)))
			c.Set("username", claims["username"].(string))
		}
		c.Next()
	}
}

// 注册接口
func Register(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		Error(c, http.StatusBadRequest, "请求参数错误"+err.Error())
		return
	}
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		Error(c, http.StatusInternalServerError, "密码加密失败"+err.Error())
		return
	}
	user.Password = string(hashPassword)
	if err := db.Create(&user).Error; err != nil {
		Error(c, http.StatusInternalServerError, "注册失败,用户名或者邮箱已存在"+err.Error())
		return
	}
	Success(c, "注册成功")
}

// 登录接口
func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "请求参数错误"+err.Error())
		return
	}
	var user User
	if err := db.Where("username=?", req.Username).First(&user).Error; err != nil {
		Error(c, http.StatusUnauthorized, "用户名不存在")
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		Error(c, http.StatusUnauthorized, "密码错误")
		return
	}
	// 登录成功生成JWT令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24 * 1).Unix(), // 过期时间1天
	})
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		Error(c, http.StatusInternalServerError, "生成JWT令牌失败"+err.Error())
		return
	}
	Success(c, "登录成功，token已生成:"+tokenString)

}

// 创建文章接口
func CreatePost(c *gin.Context) {
	userId, _ := c.Get("userId")

	var post Post
	if err := c.ShouldBind(&post); err != nil {
		Error(c, http.StatusBadRequest, "请求参数错误"+err.Error())
		return
	}
	post.UserID = userId.(uint)
	if err := db.Create(&post).Error; err != nil {
		Error(c, http.StatusInternalServerError, "创建文章失败"+err.Error())
		return
	}
	Success(c, "创建文章成功")
}

// 修改文章
func UpdatePost(c *gin.Context) {
	userId, _ := c.Get("userId")
	postId := c.Param("id")

	var oldPost Post
	if err := db.First(&oldPost, &postId).Error; err != nil {
		Error(c, http.StatusNotFound, "文章不存在")
		return
	}

	if oldPost.UserID != userId.(uint) {
		Error(c, http.StatusForbidden, "你没有权限修改该文章")
		return
	}

	var newPost Post
	if err := c.ShouldBindJSON(&newPost); err != nil {
		Error(c, http.StatusBadRequest, "请求参数错误"+err.Error())
		return
	}

	db.Model(&oldPost).Updates(map[string]interface{}{
		"title":   newPost.Title,
		"content": newPost.Content,
	})
	Success(c, "修改文章成功")
}

// 删除文章
func DeletePost(c *gin.Context) {
	userId, _ := c.Get("userId")
	postId := c.Param("id")

	var post Post
	if err := db.First(&post, postId).Error; err != nil {
		Error(c, http.StatusNotFound, "文章不存在")
		return
	}

	if post.UserID != userId.(uint) {
		Error(c, http.StatusForbidden, "你没有权限删除该文章")
		return
	}
	db.Delete(&post)
	Success(c, "删除文章成功")
}

// 获取所有文章列表
func GetPostList(c *gin.Context) {
	var posts []Post
	db.Order("created_at desc").Find(&posts)
	Success(c, posts)
}

// 获取单篇文章详情
func GetPostDetail(c *gin.Context) {
	postId := c.Param("id")

	var post Post
	if err := db.First(&post, postId).Error; err != nil {
		Error(c, http.StatusNotFound, "文章不存在")
		return
	}
	Success(c, post)
}

// 发布评论
func CreateComment(c *gin.Context) {
	userId, _ := c.Get("userId")
	var comment Comment

	if err := c.ShouldBindJSON(&comment); err != nil {
		Error(c, http.StatusBadRequest, "请求参数错误"+err.Error())
		return
	}
	comment.UserID = userId.(uint)

	if err := db.Create(&comment).Error; err != nil {
		Error(c, http.StatusInternalServerError, "发布评论失败"+err.Error())
		return
	}
	Success(c, comment)

}

// 获取某篇文章的所有评论
func GetCommentList(c *gin.Context) {
	postId := c.Param("post_id")
	var comments []Comment
	if err := db.Where("post_id=?", postId).Find(&comments).Order("created_at desc").Error; err != nil {
		Error(c, http.StatusInternalServerError, "获取评论列表失败"+err.Error())
		return
	}

	Success(c, comments)
}
func TestAuth(c *gin.Context) {
	// 从中间件获取登录用户ID
	userId, _ := c.Get("userId")
	username, _ := c.Get("username")

	c.JSON(http.StatusOK, gin.H{
		"code":     200,
		"msg":      "验证成功，你已登录",
		"user_id":  userId,
		"username": username,
	})
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// error错误响应
func Error(c *gin.Context, code int, message string) {
	fmt.Println("错误信息:", message)
	c.JSON(code, Response{
		Code:    code,
		Message: message,
		Error:   message,
	})
}

func main() {
	db, err = gorm.Open(sqlite.Open("blog.db"), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败:" + err.Error())
	}
	log.Println("数据库连接成功")

	err = db.AutoMigrate(&User{}, &Post{}, &Comment{})
	if err != nil {
		panic("建表失败：" + err.Error())
	}
	log.Println("建表成功")

	// 初始化Gin路由
	r := gin.Default()

	// 测试接口
	r.GET("/", func(c *gin.Context) {
		Success(c, "博客后端运行成功")
	})
	// 用户模块
	r.POST("/register", Register)                       // 注册接口
	r.POST("/login", Login)                             // 登录接口
	r.GET("api/posts", GetPostList)                     // 获取文章列表接口
	r.GET("api/posts/:id", GetPostDetail)               // 获取文章详情接口
	r.GET("api/post/comments/:post_id", GetCommentList) // 获取文章评论列表接口

	// 需要登录的路由
	authGroup := r.Group("/auth")
	authGroup.Use(AuthMiddleware())
	{
		authGroup.GET("/test", TestAuth)
		authGroup.POST("/post", CreatePost)       // 创建文章接口
		authGroup.PUT("/post/:id", UpdatePost)    // 修改文章接口
		authGroup.DELETE("/post/:id", DeletePost) // 删除文章接口
		authGroup.POST("/comment", CreateComment) // 发布评论接口

	}

	// 启动服务
	println("服务器启动：http://localhost:8080")
	r.Run(":8080")
}
