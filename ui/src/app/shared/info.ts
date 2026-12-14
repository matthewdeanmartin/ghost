import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import type { Topic } from '../pages/guide';

@Component({
  selector: 'g-info',
  imports: [RouterLink],
  template: `<a routerLink="/help/guide" [queryParams]="{topic: topic()}"
    [attr.aria-label]="'Help with ' + topic()" [title]="'Help with ' + topic()"></a>`,
  styles: `
    a {display:inline-grid; width:30px; height:30px; place-items:center; vertical-align:middle;
       color:var(--accent); text-decoration:none; border-radius:50%}
    a::before {content:'i'; font:bold 15px/18px Georgia,serif; text-align:center; width:18px;
       height:18px; border:1.5px solid; border-radius:50%; text-transform:none; letter-spacing:normal}
    a:hover,a:focus-visible {background:var(--info-bg); outline:2px solid currentColor}
  `,
})
export class Info {
  topic = input.required<Topic>();
}
