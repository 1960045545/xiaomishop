(function($){

    var app={
        init:function(){
    
            this.initSwiper();

            this.initNavSlide();
            this.initProductContentTab();
            this.initChoseColor();
        },
        initSwiper:function(){    
            new Swiper('.swiper-container', {
                loop : true,
                navigation: {
                  nextEl: '.swiper-button-next',
                  prevEl: '.swiper-button-prev'                 
                },
                pagination: {
                    el: '.swiper-pagination',
                    clickable :true
                }
                
            });
        },
        initNavSlide:function(){
             $("#nav_list>li").hover(function(){

                $(this).find('.children-list').show();
             },function(){
                $(this).find('.children-list').hide(); 
             })          

        },
        initProductContentTab:function () {
            $('.detail_info .detail_info_item:first').addClass('active');
            $('.detail_list li:first').addClass('active');
            $('.detail_list li').click(function () {
                var index = $(this).index();
                $(this).addClass('active').siblings().removeClass('active');
                $('.detail_info .detail_info_item').removeClass('active').eq(index).addClass('active');

            })
	    },
        initChoseColor:function(){
            var _that = this
            $("#color_list .banben").first().addClass("active")
            $("#color_name").html($("#color_list .active .yanse").html())
            $("#color_list .banben").click(function(){
                $(this).addClass('active').siblings().removeClass("active");
                $("#color_name").html($("#color_list .active .yanse").html())
                // 点击颜色切换到对应的图库
                var goodsId = $(this).attr("goods_id")
                var colorId = $(this).attr("color_id")
                $.post("/detail/getimageList", {"goodsId":goodsId, "colorId":colorId}, function(response){
                    // console.log(response)
                    if (response.success){
                        var swiperStr = ""
                        for (var i=0; i < response.result.length; i++){
                            swiperStr +=`<div class="swiper-slide"><img src="`+response.result[i].img_url+`" /></div>`
                        }
                        $("#item_focus").html(swiperStr)
                        _that.initSwiper()
                    }
                    
                })
            })
        },
    }   
    
    $(function(){
        app.init();
    })
})($)
