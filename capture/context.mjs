export async function gameContext(browser,s,options={}) {
  const size={width:s.width,height:s.height};
  const context=await browser.newContext({
    ...options,viewport:size,deviceScaleFactor:1,acceptDownloads:false,serviceWorkers:"block",
  });
  context.setDefaultTimeout(5000);
  context.setDefaultNavigationTimeout(15000);
  await context.route("**/*",async route=>{
    let allowed=false;
    try{allowed=new URL(route.request().url()).origin===s.origin;}catch{}
    if(allowed)await route.continue();else await route.abort();
  });
  await context.routeWebSocket("**/*",ws=>ws.close());
  const page=await context.newPage();
  context.on("page",other=>{if(other!==page)void other.close().catch(()=>{});});
  return {context,page};
}

export async function navigateGame(page,s){
  const response=await page.goto(s.url,{waitUntil:"load"});
  if(!response?.ok()||new URL(page.url()).origin!==s.origin)throw new Error("game navigation failed");
}
