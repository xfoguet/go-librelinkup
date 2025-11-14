# go-librelinkup

Unofficial Go client for LibreLink API

based on: https://gist.github.com/khskekec/6c13ba01b10d3018d816706a32ae8ab2


## Why?

I'm not diabetic; my child and wife are. The official mobile app only allows me to see the latest 12‑hour values. Not enough for me.
I'll try to store locally the data and plot it via TUI or UI. This way I can just share an URL to family members and friends to see the trends without having to install the app.



## Steps

Usually you will need to perform 3 steps:

1- Auth: Log into the API with your email and password. Then extract the token.

2- Connections: Using that token, you will see all shared sensors for that account.

3- Given an accountId you will get all sensor-related data:

Latest value, previous X (for every 15 min).


## TODO

- [ ]Add Error handling for API calls (404, 401, etc)
- [ ]Transform integer values into arrows for the latest value trends.
- [ ]Add example for plotting data via UI.
- [ ]Add plotting example via TUI.


Feel free to add whatever it might miss.
