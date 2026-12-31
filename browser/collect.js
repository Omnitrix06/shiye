// Pick resource addresses only. No forms, HTML source, storage, or request headers.
(() => {
  const items = [], seen = new Set();
  let total = 0;
  function add(raw, kind = '', name = '', poster = '', base = document.baseURI) {
    if (!raw || raw.length > 8192 || items.length >= 3000 || total > 1900000 || raw.trim().startsWith('#')) return;
    try {
      const u = new URL(raw, base);
      if (!/^https?:$/.test(u.protocol) || u.username || u.password) return;
      u.hash = '';
      if (u.href.length > 8192 || seen.has(u.href)) return;
      if (!kind && !/\.(?:jpe?g|gif|png|bmp|avif|svg|webp|heic|ico|mp4|mkv|mov|avi|webm|mp3|m4a|wav|aac|flac|ogg|opus|pdf|epub|docx?|xlsx?|pptx?|csv|txt|md|zip|rar|7z|gz|tar|json|js|css|woff2?|ttf|otf|srt|vtt|m3u8|mpd)$/i.test(u.pathname) &&
          ![...u.searchParams.keys()].some(x=>['filename','file','download','format','fm'].includes(x))) return;
      seen.add(u.href);
      const preview = poster && poster.length < 8192 && /^https?:\/\//i.test(poster) ? poster : '';
      items.push({link:u.href,kind,name:String(name||'').slice(0,150),poster:preview});
      total += u.href.length + preview.length + 64;
    } catch {}
  }
  function css(src,base) {
    if(!src || src==='none' || !src.includes('url(')) return;
    for(const m of src.matchAll(/url\(\s*["']?([^"')]+)["']?\s*\)/gi)) add(m[1], 'image', '', '', base);
  }
  const els=document.querySelectorAll('img,source,video,audio,track,a[download],a[href],link,script[src],object[data],embed[src],image,meta[content],[data-bg],[data-background-image]');
  for (const el of els) {
    if(items.length>=3000 || total>1900000)break;
    const tag=el.localName, attr=k=>el.getAttribute(k)||'';
    if(['img','source','video','audio'].includes(tag)){
      const media=tag==='source'?el.parentElement:el;
      const k=['video','audio'].includes(media?.localName)?media.localName:'image';
      const poster=media?.poster||'';
      for(const v of [el.currentSrc,attr('src'),attr('data-src'),attr('data-original'),attr('data-lazy-src'),attr('data-full'),attr('data-actualsrc'),attr('data-zoom-image')]) add(v,k,'',poster);
      add(poster,'image');
      for(const srcset of [attr('srcset'),attr('data-srcset')]){
        for(const m of srcset.matchAll(/(?:^|,\s*)([^,\s]+)(?:\s+[\d.]+[wx])?/g)) {
          if(!srcset.includes('data:')) add(m[1],'image');
        }
      }
    }else if(tag==='a')add(attr('href'),el.hasAttribute('download')?'other':'',attr('download'));
    else if(tag==='image')add(attr('href')||attr('xlink:href'),'image');
    else if(tag==='track')add(attr('src'),'doc');
    else if(tag==='script')add(attr('src'),'code');
    else if(tag==='object'||tag==='embed')add(attr('data')||attr('src'),'other');
    else if(tag==='link'){
      const rel=attr('rel').toLowerCase();
      if(rel.includes('icon'))add(el.href,'image');
      else if(/stylesheet|modulepreload/.test(rel))add(el.href,'code');
      else if(rel.includes('preload'))add(el.href,({style:'code',script:'code',image:'image',audio:'audio',video:'video',font:'font'})[el.as]||'');
    }else if(tag==='meta'){
      const key=attr('property')||attr('name');
      if(/^(og|twitter):image(:url|:src|:secure_url)?$/i.test(key))add(el.content,'image');
    }
    const bg=attr('data-bg')||attr('data-background-image');
    if(bg && bg.includes('url('))css(bg);else add(bg,'image');
  }
  const nodes=document.getElementsByTagName('*');
  for(let i=0;i<Math.min(nodes.length,3500)&&items.length<3000;i++){
    css(getComputedStyle(nodes[i]).backgroundImage);
  }
  for(const sheet of document.styleSheets){
    try{
      for(const rule of sheet.cssRules)if(rule.type===CSSRule.FONT_FACE_RULE)
        css(rule.style.getPropertyValue('src'),sheet.href||document.baseURI);
    }catch{} // Cross-origin stylesheets may not be readable.
  }
  return {items,limited:items.length>=3000||total>1900000};
})()
