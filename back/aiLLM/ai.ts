import express,{type Request,type Response} from "express"
import {HumanMessage,AIMessage} from "@langchain/core/messages"
import {ChatOpenAI} from "@langchain/openai"
import { readFileSync } from "node:fs"

const config = JSON.parse(readFileSync(new URL("../config.json", import.meta.url), "utf8"))
if (typeof config.deepseek_api_key !== "string" || !config.deepseek_api_key.trim()) {
    throw new Error("Set deepseek_api_key in back/config.json")
}

const app=express()
app.use(express.json())
function createmodel():ChatOpenAI{
return new ChatOpenAI({
    apiKey: config.deepseek_api_key,
    model:"deepseek-v4-pro",
    temperature:0.7,
    configuration:{
        baseURL:"https://api.deepseek.com",
    },
})
}
type message={
    role:string,
    content:string,
}
app.post("/ai/llm",async function(request:Request,response:Response){
const allay=request.body.data as message[]
const cfmessage =allay.map((item)=>{
    if (item.role=="user"){
        return new HumanMessage({
            content:item.content,
        })
    }else{
        return new AIMessage({
            content:item.content,
        })
    }
})
   try{ const model=createmodel()
    const stream=await model.stream(cfmessage)
    response.setHeader("Content-Type","text/plain;charset=utf-8")
    response.setHeader("Cache-Control","no-cache")
    for await(const chunk of stream){
        response.write(chunk.content)
    }
    response.end()
}catch(err){
    console.log("err in backendai")
     response.status(500)
     response.end()
}

})
app.listen(3000,"127.0.0.1")