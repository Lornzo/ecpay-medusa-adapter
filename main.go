package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {

	var (
		runPort string      = os.Getenv("RUN_PORT")
		router  *gin.Engine = gin.Default()
	)

	router.POST("", CORSHanlder, CallbackHandler)

	router.GET("health", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "OK")
	})

	if runPort == "" {
		runPort = "8080"
	}

	router.Run(":" + runPort)

}

func CORSHanlder(ctx *gin.Context) {

	var origins string = os.Getenv("CORS_ORIGINS")

	if origins == "" {
		origins = "*"
	}

	ctx.Writer.Header().Set("Access-Control-Allow-Origin", origins)
	ctx.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
	ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, x-auth-id, x-auth-token")
	ctx.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length")
	ctx.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

	// 如果是OPTIONS請求，直接回應204 No Content
	if ctx.Request.Method == http.MethodOptions {
		ctx.AbortWithStatus(http.StatusNoContent)
		return
	}

	ctx.Next()
}

func CallbackHandler(ctx *gin.Context) {

	var (
		medusaDST string = os.Getenv("MEDUSA_DST")
		dataJSON  []byte
		err       error
		dstMap    url.Values
		dstData   map[string]interface{} = make(map[string]interface{})
	)

	if err = ctx.Request.ParseForm(); err != nil {
		log.Fatalln("ParseForm error:", err)
		ctx.AbortWithError(http.StatusBadRequest, err)
		return
	}

	dstMap = ctx.Request.PostForm

	for key, values := range dstMap {
		switch len(values) {
		case 0:
			dstData[key] = nil
		case 1:
			dstData[key] = values[0]
		default:
			dstData[key] = values
		}
	}

	if dataJSON, err = json.Marshal(dstData); err != nil {
		log.Fatalln("Marshal error:", err)
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	log.Println("accept ecpay callback data:", string(dataJSON))

	if medusaDST != "" {

		log.Println("sending to medusa dst:", medusaDST)

		var resp *http.Response

		if resp, err = http.Post(medusaDST, "application/json", bytes.NewBuffer(dataJSON)); err != nil {
			log.Println("http.Post error:", err)
			ctx.AbortWithError(http.StatusInternalServerError, err)
			return
		}

		if resp.StatusCode != http.StatusOK {
			err := fmt.Errorf("medusa dst status code: %d", resp.StatusCode)
			log.Println("StatusCode error:", err)
			ctx.AbortWithError(http.StatusInternalServerError, err)
			return
		}

	}

	ctx.String(http.StatusOK, "1|OK")
}
