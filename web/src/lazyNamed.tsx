import { lazy, type ComponentType, type LazyExoticComponent } from 'react';
import { Spinner } from './components/ui';

// A lazily loaded component named by its export, and the indicator shown while
// one loads. Shared by App.tsx (the boot path) and SignedIn.tsx (the signed-in
// part), so that both draw the same wait (19 December 2026).
// Dışa aktarma adıyla tembel yüklenen bileşen ve yüklenirken görünen gösterge;
// App.tsx ile SignedIn.tsx aynı beklemeyi çizer.
export function lazyNamed<TModule, TKey extends keyof TModule>(
  loader: () => Promise<TModule>,
  name: TKey,
): LazyExoticComponent<Extract<TModule[TKey], ComponentType<any>>> {
  return lazy(async () => ({
    default: (await loader())[name] as Extract<TModule[TKey], ComponentType<any>>,
  }));
}

export function PageLoading() {
  return (
    <div className="flex min-h-64 items-center justify-center">
      <Spinner />
    </div>
  );
}
