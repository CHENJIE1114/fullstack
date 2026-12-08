<script setup lang="ts">
import {useRouter} from "vue-router"
import {ref }from "vue"
const router=useRouter()
const name=ref("")
function entercon(){
router.push({
    path:"/con",
   query:{
    name:name.value.trim()||"rei",
   },
})
}

</script>
<template>
    <div class="div1">

        <div class="decoration"></div>
        <div class="decoration1"></div>

        <div class="div2">
            <div class="div21">
                <p class="p1">公共聊天 多人在线</p>
                <div class="div23">
                     <div class="div22"></div>
                     <p></p>
                </div>
            </div>
            <p class="p2">在下方输入本次聊天的名字即可进入聊天</p>
            <p class="p3">默认名字是 rei</p>
            <form @submit.prevent="entercon">
                <input placeholder="请输入聊天名字"  v-model="name">
                <button>进入聊天</button>
            </form>
        </div>
    </div>

</template>
<style scoped>
form{
    display:flex;
    gap:9px;
    justify-content:center;
   margin-top:30px;
   
}
input{
    width:400px;font-size:18px;
    line-height:2.4;
    background:none;
    outline:none;
    border:2px solid rgb(127, 170, 220);
    border-radius:8px;
}
button{
    background:rgb(119, 214, 119);
    padding:5px 30px;
     border-radius:8px;
       border:none;
}
button:hover{
     background:rgb(35, 232, 35);
}
p{
    margin:0;
}
.p3{
    font-size:20px;
    margin-left:19px;
    margin-top:18px;
}
.p2{
    font-size:26px;
    margin-left:16px;
}
.p1{
    margin:10px;
    font-size:20px;
}
.div23{
    display:flex;
    justify-content:space-between;
    align-items:baseline;
    gap:5px;
}
.div21{
    display:flex;
    justify-content:space-between;
    align-items:baseline;
    padding:7px;
    background:rgb(210, 210, 229);
}
.div22{
    width:12px;
    height:12px;
    background:rgb(99, 231, 99);
    border-radius:50%;
    box-shadow:0 0 5px rgb(139, 228, 139);
}

*{
    box-sizing:border-box;
}
.div1{
    width:100%;
    height:82vh;
    display:grid;
    place-items:center;
    position:relative;
    overflow:hidden;
}
.div2{
    position:relative;
    z-index:3;
    width:43%;
    height:27vh;
   border:4px solid rgb(228, 198, 198);
   border-radius:10px;
   background:rgb(222, 239, 222);
}

.decoration{
    position:absolute;
    top:90vh;
    left:60vw;
    transform-origin:left center;
    transform:rotate(-37deg);
    width:60vw;
    height:1vh;
    background:rgb(127, 127, 230);
}
.decoration1{
    position:absolute;
    top:0vh;
    left:-3vw;
    transform-origin:left center;
    transform:rotate(30deg);
    width:130vw;
    height:1vh;
    background:rgb(218, 78, 99);
    z-index:0;
}
</style>