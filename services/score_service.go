package services

import (
    "encoding/json"
    "fmt"
    "cricket-score-checker/api"
    "cricket-score-checker/models"
)

func GetLiveMatches() {
    data, err := api.FetchLiveScores()
    if err != nil {
        fmt.Println("Error fetching scores:", err)
        return
    }

    var response models.ApiResponse
    if err := json.Unmarshal(data, &response); err != nil {
        fmt.Println("Error parsing JSON:", err)
        return
    }

    // Loop through matches
    for _, typeMatch := range response.TypeMatches {
        for _, series := range typeMatch.SeriesMatches {
            for _, match := range series.SeriesAdWrapper.Matches {
                fmt.Printf("%s: %s vs %s\n",
                    match.MatchInfo.MatchDesc,
                    match.MatchInfo.Team1.TeamName,
                    match.MatchInfo.Team2.TeamName)

                // Agar score fields available hain to print karo
                fmt.Printf("   %s Score: %d/%d in %.1f overs\n",
                    match.MatchInfo.Team1.TeamName,
                    match.MatchScore.Team1Score.Runs,
                    match.MatchScore.Team1Score.Wickets,
                    match.MatchScore.Team1Score.Overs)

                fmt.Printf("   %s Score: %d/%d in %.1f overs\n\n",
                    match.MatchInfo.Team2.TeamName,
                    match.MatchScore.Team2Score.Runs,
                    match.MatchScore.Team2Score.Wickets,
                    match.MatchScore.Team2Score.Overs)
            }
        }
    }
}

