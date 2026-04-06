$(function(){
    loginapp.init();
})
var loginapp ={
    init:function(){
        this.getCaptcha()
        this.imageChange()
    },
    getCaptcha: function(){
        $.get("/admin/captcha?t="+Math.random(), function(response){
            console.log(response)
            $("#captchaId").val(response.CaptchaId)
            $("#captchaImg").attr("src",response.CaptchaImage)
        })
    },
    imageChange:function(){
        var that = this;
        $("#captchaImg").click(function(){
            that.getCaptcha()
        })
    }
}