package model

/*
*
用户登录的响应体
*/
type UserLoginVo struct {
	AccessToken  string `json:"access_token"`  // 访问的token
	RefreshToken string `json:"refresh_token"` // 刷新token
}
