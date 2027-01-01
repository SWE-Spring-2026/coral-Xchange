import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { DiscoverPage } from './discover-page';

describe('DiscoverPage', () => {
  let component: DiscoverPage;
  let fixture: ComponentFixture<DiscoverPage>;
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DiscoverPage],
      // Fake HTTP, so tests never call the real news API.
      providers: [provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    fixture = TestBed.createComponent(DiscoverPage);
    component = fixture.componentInstance;
    http = TestBed.inject(HttpTestingController);
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should load articles', () => {
    component.load_selected_news('general');
    http.expectOne((req) => req.url.includes('category=general')).flush([{ headline: 'Test' }]);
    expect(component.news().length).toBe(1);
  });

  it('should change news type', () => {
    component.changeNews('forex');
    expect(component.news_type).toBe('forex');
  });
});