import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Type } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

/**
 * Renders a page against a fake server: `answer` flushes whatever requests the
 * page made. Inputs (route params) are set before the first request.
 */
export async function renderPage<T>(
  page: Type<T>,
  answer: (c: HttpTestingController) => void,
  inputs: Record<string, unknown> = {},
): Promise<{ el: HTMLElement; f: ComponentFixture<T>; http: HttpTestingController }> {
  TestBed.configureTestingModule({
    imports: [page],
    providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
  });
  const f = TestBed.createComponent(page);
  for (const [k, v] of Object.entries(inputs)) f.componentRef.setInput(k, v);
  TestBed.tick(); // runs the resource's effect, which sends the request
  const http = TestBed.inject(HttpTestingController);
  answer(http);
  await f.whenStable();
  f.detectChanges();
  return { el: f.nativeElement as HTMLElement, f, http };
}

/**
 * Lets a write's promise settle and re-renders, WITHOUT waiting for
 * stability: the page may now have a request open that the test has yet to
 * answer, and waiting for it would deadlock.
 */
export async function settle<T>(f: ComponentFixture<T>) {
  await new Promise((r) => setTimeout(r));
  TestBed.tick();
  f.detectChanges();
}

/** After the last answer: wait for the page to finish, then re-render. */
export async function finish<T>(f: ComponentFixture<T>) {
  await f.whenStable();
  f.detectChanges();
}
