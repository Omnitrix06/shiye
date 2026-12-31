// The current document performs a normal same-origin GET. Only selected
// response metadata and binary chunks are returned to the local application.
(req => {
  const key='__shiye_'+req.Key;
  if(req.Op==='abort'){
    window[key]?.abort();
    delete window[key];
    return {done:true};
  }
  if(req.Op==='next'){
    const state=window[key];
    if(!state)return {error:'expired'};
    return state.take();
  }
  const url=new URL(req.Link);
  if(location.origin!==url.origin || !/^https?:$/.test(url.protocol)) return {error:'origin'};
  const ac=new AbortController();
  let ready=null, reader=null, buffer=null;
  const read=async()=>{
    try{
      if(!buffer || !buffer.byteLength){
        const part=await reader.read();
        if(part.done){ready={done:true};return}
        buffer=part.value;
      }
      const part=buffer.subarray(0,192*1024);
      buffer=buffer.subarray(part.length);
      let raw='';
      for(let p=0;p<part.length;p+=8192) raw+=String.fromCharCode(...part.subarray(p,p+8192));
      ready={data:btoa(raw)};
    }catch{ready={error:'read'}}
  };
  const state={
    abort:()=>ac.abort(),
    take:()=>{
      const value=ready;
      if(!value)return {pending:true};
      ready=null;
      if(value.error || value.done){delete window[key];ac.abort()}
      else read();
      return value;
    }
  };
  Object.defineProperty(window,key,{value:state,configurable:true});
  const headers=req.Range?{Range:req.Range}:{};
  fetch(url,{method:'GET',credentials:'same-origin',mode:'cors',headers,referrerPolicy:'strict-origin-when-cross-origin',signal:ac.signal})
    .then(r=>{
      const get=x=>r.headers.get(x)||'';
      if(!r.ok || !r.body){ready={error:'http',status:r.status};return}
      const type=get('Content-Type').split(';')[0].trim().toLowerCase();
      if(type==='text/html'||type==='application/xhtml+xml'){ready={error:'login'};return}
      reader=r.body.getReader();
      ready={status:r.status,type,disposition:get('Content-Disposition'),length:get('Content-Encoding')?'':get('Content-Length'),range:get('Content-Range'),accept:get('Accept-Ranges')};
    }).catch(()=>{ready={error:'fetch'}});
  return {pending:true};
})
