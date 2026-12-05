import {validateScenario} from "./scenario.mjs";

export const FPS=30;
export function frameSchedule(scenario){
  const s=validateScenario(scenario);
  if(s.duration_ms>30000||s.duration_ms%100!==0)throw new Error("fixed capture requires 1–30 seconds in 100 ms increments");
  let at=0;
  const events=[];
  for(const step of s.steps){
    if(step.type==="wait")at+=step.ms;
    else if(step.type==="hold"){
      events.push({at,type:"down",key:step.key});
      at+=step.ms;
      events.push({at,type:"up",key:step.key});
    }else events.push({at,type:"click",x:step.x,y:step.y});
  }
  return {scenario:s,events,count:s.duration_ms*FPS/1000};
}

// A frame is sampled at the end of each virtual frame interval.
export function frameTime(index){return Math.round((index+1)*1000/FPS);}
