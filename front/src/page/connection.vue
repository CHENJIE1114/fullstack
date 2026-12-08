<script setup lang="ts">
import {ref,onBeforeUnmount,onMounted,nextTick} from "vue"
import {useRoute,useRouter} from "vue-router"
type chat={
    type :string
    content:string
    name:string
    time:string
    count:number
    userid:number
}

const wsProtocol = location.protocol === "https:" ? "wss:" : "ws:"
const wb = new WebSocket(`${wsProtocol}//${location.host}/api/chat`)
const messages=ref<chat[]>([])
const route=useRoute()
const router=useRouter()
const name=route.query.name
const content=ref("")
const userid=Number(localStorage.getItem("userid"))
let deleting=false
let count=0
onBeforeUnmount(()=>{
     wb.close(1000,"user_out")}
)
function exit(){
    router.push("/publiccon")
}

wb.onopen=()=>{

    wb.send(JSON.stringify(
        {
            type:"in",
            name:name,
            content:`${name}进入聊天`,
            userid:userid
        }
    ))
}
const listscroll=ref<HTMLElement|null>(null)
wb.onmessage=async (event)=>{
    const data=JSON.parse(event.data)
    if ("historychats" in data){
        messages.value=data.historychats??[]
        await nextTick()
        if(listscroll.value){
        listscroll.value.scrollTo({
            top:listscroll.value.scrollHeight,
            behavior:"smooth",
        })
    }
        return
    }
    messages.value.push(data)
    count=messages.value[messages.value.length-1].count
}
function send(){
    if (!content.value.trim()){
        return
    }
wb.send(JSON.stringify({
    type:"chat",
    name:name,
    content:content.value,
    userid:userid,
}))

content.value=""

}
function formattime(time :string):string{
    return new Date(time).toLocaleString("zh-CN",{hour12:false})
}
function chatname(name:string){
    return name[0]

}

   async function deletehis(){
        try{
            deleting=true
            const response=await fetch("/api/deletehis",{ 
               method:"POST",
            headers:{"Content-Type":"application/json"},
            body:JSON.stringify({
                userid:userid,
            })})
            if (!response.ok){
                return
            }
            
            messages.value=[]
           
        }catch{
            return
        }finally{
            deleting=false
        }
    }
</script>
<template>
<div class="div1">
    <div class="line1"></div>
    <div class="line2"></div> 
    
        <div class="div23">
             <div class="div22"></div>
             <p>在线人数 : {{count}}</p>
        </div>

         <div class="content">
        <div class="chat" ref="listscroll">
            <div v-for="value in messages">
            <div v-if="value.type=='in'||value.type==`out`">
                    <p class="p0">{{ formattime(value.time) }}</p>
                    <p class="p1">{{value.content}}</p>
            </div>
             <div v-else-if="value.userid==userid">
                     <p class="p0">{{ formattime(value.time) }}</p>
                     <p class="nowname1">{{ value.name }}</p>
                     <div class="user1">
                       
                    <p class="p2">{{value.content}}</p> 
                    <div class="user"></div>
                     </div>
            </div>
             <div v-else>
                    <p class="p0">{{ formattime(value.time) }}</p>
                      <p class="nowname2">{{ value.name }}</p>
                    <div class=user2>
                         <div class="userr"></div>
                    <p class="p3">{{value.content}}</p>
                    </div>
            </div>
        </div>
        </div>
       

        <form @submit.prevent="send" class="form">
            <textarea class="input1" placeholder=". . ." v-model="content" > 
            </textarea>   
            <button class="button1">↑</button>
        </form>

    </div>
    <button class="button2" @click="exit">x</button>
    <button class="button3" @click="deletehis">删除对话</button>
</div>
</template>
<style scoped>
.nowname1{
    font-size:15px;
    margin:0;
    padding:0;
    
    text-align:end;
   margin-right:10px;
   margin-bottom:2px;
}
.nowname2{
    font-size:15px;
    margin:0;
    padding:0;
    
    text-align:start;
   margin-left:10px;
   margin-bottom:2px;
}
.user{
    width:17px;
    height:17px;
    border-radius:50%;
    border:0.5px solid pink;;
    background:rgb(59, 112, 224);
    margin-top:8px;
    padding-left:8px;
    box-shadow:0 0 0 3px rgb(152, 152, 231);
}
.userr{
    width:17px;
    height:17px;
    border-radius:50%;
    border:0.5px solid pink;;
    background:rgb(26, 226, 83);
    margin-top:8px;
    padding-left:8px;
    box-shadow:0 0 0 3px rgb(177, 236, 142);
}
.user1{
  display:flex;
  justify-content:flex-start;
gap:10px;
width:fit-content;
margin-right:12px;
margin-left:auto;
}
.user2{
    display:flex;
  justify-content:flex-start;
gap:10px;
width:fit-content;
margin-left:12px;
margin-right:auto;
}
.chat{
    
    height:100%;
    
    overflow-y:auto;
    padding-bottom:100px;
    scrollbar-width:none;
 }
.p0{
    font-size:9px;
    color:rgb(241, 241, 241);
    text-align:center;
    margin:0;
    padding:0;
}
.p1{
    font-size:10px;
    color:rgb(237, 230, 230);
    text-align:center;
    margin:3px;
   
}
.p2{
    font-size:15px;
    line-height:1.8;
    color:white;
   background:transparent;
    padding:1px 4px;
    width:fit-content;
    border-radius:5px;
     max-width:52vw;
    white-space: pre-wrap;
     overflow-wrap:anywhere;
     margin:0;
     padding:10px;
     border:1px solid rgb(242, 213, 235);
}
.p3{
    font-size:15px;
    margin:0;
    line-height:1.8;
    color:white;
   background: transparent;
    border-radius:3px;
    margin-left:0;
    max-width:52vw;
    padding: 8px;
    width:fit-content;
    border-radius:5px;
     white-space: pre-wrap;
     overflow-wrap:anywhere;
      border:1px solid rgb(242, 213, 235);
}
.div23{
    position:absolute;
    left:25vw;
    top:11vh;
    display:flex;
   width:fit-content;
    align-items:baseline;
    gap:5px;
}
.div22{
    width:12px;
    height:12px;
    background:rgb(99, 231, 99);
    border-radius:50%;
    box-shadow:0 0 5px rgb(139, 228, 139);
}
.button1{
    color:white;
    font-size:17px;
    background:rgb(111, 251, 111);
    border:none;
    width:25px;
    height:25px;
    border-radius:50%;
}
.button1:hover{
background:rgb(47, 227, 47);
}
.input1{
    width:37vw;
    font-size:16px;
    border:none;
    resize:vertical;
    max-height:75px;
    background:transparent;
    outline:none;
    scrollbar-width:none;
}
.form {
 background:rgb(194, 219, 226);
    position:absolute;
    bottom:2.5vh;
     width:fit-content;
     left:50%;
     transform:translateX(-50%);
   border:3px solid rgb(239, 220, 220);
   display:flex;
   gap:4px;
   padding:5px;
   align-items:center;
   z-index:4;
   border-radius:6px;
   margin-bottom:14px;
}
.button2{
    position:absolute;
    top:91.5vh;
    right:23vw;
   
     color:white;
    font-size:17px;
    background:rgb(226, 126, 106);
    border:none;
    width:33px;
    height:33px;
    border-radius:50%;
}
.button2:hover{
    background:red;
}
.button3{
    position:absolute;
    top:91.5vh;
    right:15vw;
   
     color:white;
    font-size:17px;
    background:rgb(226, 126, 106);
    border:none;
    width:100px;
    height:33px;
    border-radius:20px;
}
.button3:hover{
    background:red;
}
.content{
    position:absolute;
    border:3px solid rgb(214, 236, 214);
    width:62vw;
    height:70vh;
    top:17vh;
    left:50%;
    transform:translateX(-50%);
    background:transparent;
    z-index:2;
    padding:1px;
   
}
*{
    box-sizing:border-box;
}
.div1{
    width:100%;
   overflow:hidden;
    height:100vh;
    position:relative;
    background-image:url("../image/d.png");
 
}
.line1{
    border:3px solid #f4f0f0;
   bottom:30vh;
    width:100%;
    left:66vw;
    position:absolute;
    box-shadow:0 0 10px 2px white;
    animation:line1 2.7s linear infinite;
    z-index:0;
    transform:rotate(-27deg);

}
@keyframes line1{
    0%{
        opacity:1;
    }
    50%{
         opacity:0.25;
    }
    100%{
        opacity:1;
    }
}
.line2{
    border:3px solid #f4f0f0;
    top:83vh;
    width:130vw;
    position:absolute;
    right:-1vw;
    box-shadow:0 0 10px 2px rgb(248, 246, 246);
     animation:line2 3s linear 0.5s infinite;
    z-index:0;
    transform-origin:right center;
    transform:rotate(-7deg);
}
@keyframes line2{
    0%{
        opacity:1;
    }
    50%{
         opacity:0.25;
    }
    100%{
        opacity:1;
    }
}
</style>