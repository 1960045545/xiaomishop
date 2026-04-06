(function($){
    var app={
        init:function(){             
            this.changeCartNum();       
            this.deleteConfirm();
            this.initCheckBox();
        },
        deleteConfirm:function(){
            $('.delete').click(function(){    
                var flag=confirm('您确定要删除吗?');
                return flag
            })
    
        },
        initCheckBox(){
            $("#checkAll").click(function(){
                var chechedAllNum = $(".cart_list :checkbox").size();
                // 全选反选需要进行状态更新
                if(this.checked){
                    $(":checkbox").prop("checked", true);
                    $("#choosedNum").html(chechedAllNum)
                    $.get("/cart/checkedAll", function(response){
                        $("#allPrice").html(response.totalPrice+"元")
                    }) 
                }else{
                    $(":checkbox").prop("checked", false);
                    $("#choosedNum").html(0)
                    $("#allPrice").html("0元")
                    $.get("/cart/uncheckedAll")
                }
            });
            var _that = this;
            $(".cart_list :checkbox").click(function(){
                _that.isCheckedAll();
                var goods_id=$(this).attr("goods_id")
                var goods_color=$(this).attr("goods_color")
                $.get("/cart/chooseGoods?goods_id="+goods_id+"&goods_color="+goods_color, function(response){
                    console.log(response)
                    $("#allPrice").html(response.total_price+"元")
                    $("#choosedNum").html(response.choosed)
                })

            });
        },
        isCheckedAll(){
            var chechedAllNum = $(".cart_list :checkbox").size();
            var checkedNum = 0;
            $(".cart_list :checkbox").each(function(){
                if ($(this).prop("checked")){
                    checkedNum++;
                }
            });
            if (checkedNum == chechedAllNum){
                $("#checkAll").prop("checked", true)
            }else{
                $("#checkAll").prop("checked", false)
            }
        },
        changeCartNum(){
            $('.decCart').click(function(){               
                var goods_id=$(this).attr("goods_id")
                var goods_color=$(this).attr("goods_color")
                var _that=this
                $.get("/cart/desCart?goods_id="+goods_id+"&goods_color="+goods_color, function(response){
                    if(response.success){
                        $(_that).siblings(".input_center").find("input").val(response.num)
                        $(_that).parent().parent().siblings(".totalPrice").html(response.curr_price+"元")
                        $("#allPrice").html(response.total_price+"元")
                    }
                })

            });
            $('.incCart').click(function(){             
                var goods_id = $(this).attr("goods_id")
                var goods_color = $(this).attr("goods_color")
                var _that = this
                $.get("/cart/incCart?goods_id="+goods_id+"&goods_color="+goods_color, function(response){
                    if (response.success){
                        $(_that).siblings().find("input").val(response.num)
                        $(_that).parent().parent().siblings(".totalPrice").html(response.curr_price+"元")
                        $("#allPrice").html(response.total_price+"元")
                    }
                })
            });
            $("#num").change(function(){
                var goods_id = $(this).attr("goods_id")
                var goods_color = $(this).attr("goods_color")
                var _that = this
                var num = $(this).val()
                $.get("/cart/changeCart?goods_id="+goods_id+"&goods_color="+goods_color+"&num="+num, function(response){
                    if (response.success){
                        $(_that).siblings().find("input").val(response.num)
                        $(_that).parent().parent().parent().siblings(".totalPrice").html(response.curr_price+"元")
                        $("#allPrice").html(response.total_price+"元")
                    }else if(!response.success && num > 99){
                        alert("不能超过99个")
                        $(_that).val(response.num)
                    }else if(!response.success && num < 1){
                        alert("最少1个")
                        $(_that).val(response.num)
                    }
                })
            })
        }
    }
    $(function(){
        app.init();
    })    
})($)
