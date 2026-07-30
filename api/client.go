package api

import (
    "net/http"
    "io/ioutil"
    "cricket-score-checker/config"
)

func FetchLiveScores() ([]byte, error) {
    req, _ := http.NewRequest("GET", config.BaseURL, nil)
    req.Header.Add("X-RapidAPI-Key", config.RapidAPIKey)
    req.Header.Add("X-RapidAPI-Host", config.RapidAPIHost)

    res, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

    return ioutil.ReadAll(res.Body)
}
