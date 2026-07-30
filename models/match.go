package models

type ApiResponse struct {
    TypeMatches []struct {
        MatchType    string `json:"matchType"`
        SeriesMatches []struct {
            SeriesAdWrapper struct {
                Matches []Match `json:"matches"`
            } `json:"seriesAdWrapper"`
        } `json:"seriesMatches"`
    } `json:"typeMatches"`
}

type Match struct {
    MatchInfo struct {
        MatchDesc string `json:"matchDesc"`
        Team1     struct {
            TeamName string `json:"teamName"`
        } `json:"team1"`
        Team2 struct {
            TeamName string `json:"teamName"`
        } `json:"team2"`
    } `json:"matchInfo"`

    MatchScore struct {
        Team1Score struct {
            Runs    int     `json:"runs"`
            Wickets int     `json:"wickets"`
            Overs   float64 `json:"overs"`
        } `json:"team1Score"`
        Team2Score struct {
            Runs    int     `json:"runs"`
            Wickets int     `json:"wickets"`
            Overs   float64 `json:"overs"`
        } `json:"team2Score"`
    } `json:"matchScore"`
}

