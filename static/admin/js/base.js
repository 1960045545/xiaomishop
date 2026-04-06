$(function(){
	baseapp.init()
	$(window).resize(function(){
		baseapp.resizeIframe();
	})
})
var baseapp ={
    init:function(){
        this.initAside()
        this.confirmDelete()
		this.resizeIframe()
		this.changeStatus()
		this.changeSpanNum()
	},
    initAside: function(){
		$('.aside h4').click(function(){		
			
			$(this).siblings('ul').slideToggle();
		})
    },
	resizeIframe:function(){
		$("#rightMain").height($(window).height()-80)
	},
    confirmDelete:function(){
        $(".delete").click(function(){
			var flag = confirm("Are you sure delete?")
			return flag
		})
    },
	// 封装ajax接口异步修改状态，前端
	changeStatus: function(){
		$(".chStatus").click(function(){
			var dataId = $(this).attr("data-id")
			var table = $(this).attr("data-table")
			var field = $(this).attr("data-field")
			var el = $(this)
			$.get("/admin/changeStatus", {id: dataId, table:table, field:field}, function(response){
				if (response.success){
					if (el.attr("src").indexOf("yes") != -1){
						el.attr("src", "/static/admin/images/no.gif")
					}else{
						el.attr("src", "/static/admin/images/yes.gif")
					}
				}
			})
		})
	},
	// ajax异步修改排序,点击变成文本框进行修改
	changeSpanNum:function(){
		$(".spanNum").click(function(){
			// 获取值
			var dataId = $(this).attr("data-id")
			var table = $(this).attr("data-table")
			var field = $(this).attr("data-field")
			var value = $(this).attr("data-value")
			var el = $(this)
			//  创建input节点
			var input = $("<input style='width:60px' value=''/>");
			// 将input的值放入el里，替换value
			el.html(input)
			// input获取焦点 给input赋值
			$(input).trigger("focus").val(value)
			// input点击后不在触发span里的事件chSort
			$(input).click(function(e){
				e.stopPropagation()
			})
			// 鼠标移开后给span赋值并处罚ajax请求
			$(input).blur(function(){
				var inputNum=$(this).val()
				// 触发ajax请求
				$.get("/admin/changeNum", {id: dataId, table:table, field:field, value:inputNum}, function(response){
					console.log(response)
					if (response.success){
						// 及时更新文本框内容
						el.html(inputNum)
						el.attr("data-value", inputNum)
					}else{
						el.html(value)
					}
				})
			})
		})
	}
}