# Project Notes

## App.tsx

```
import React from 'react';

function App(): JSX.Element {
  return (
    <div className="App">
      <h1>Welcome to the App</h1>
      <p>This is a simple React application.</p>
    </div>
  );
}

export default App;
```

## index.html

```
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta name="theme-color" content="#000000" />

    <title>Tic-Tac-Toe - Let's Go!</title>
  </head>
  <body>
    <noscript>You need to enable JavaScript to run this app.</noscript>
    <div id="root"></div>
    <script type="module" src="/src/index.tsx"></script>
  </body>
</html>

```
