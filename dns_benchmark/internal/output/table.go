package output

import (
    "fmt"
    "strings"

    "dns/internal/model"
)

// PrintResults — выводит результаты в консоль
func PrintResults(result model.CheckResult) {
    fmt.Println("\n╔══════════════════════════════════════════════════╗")
    fmt.Println("║         DNS Security Tester — Результаты         ║")
    fmt.Println("╚══════════════════════════════════════════════════╝\n")

    for _, server := range result.Servers {
        printServerResult(server)
    }

    printWinner(result)
}

func printServerResult(server model.ServerResult) {
    fmt.Printf("Сервер: %s (%s)\n", server.Server.Name, server.Server.IP)
    fmt.Println(strings.Repeat("─", 55))
    fmt.Printf("%-15s %8s %8s %8s %8s\n", "Категория", "Всего", "Заблок", "Пропущ", "%")
    fmt.Println(strings.Repeat("─", 55))

    for _, cat := range server.Categories {
        fmt.Printf("%-15s %8d %8d %8d %7.1f%%\n",
            cat.Category,
            cat.TotalCount,
            cat.BlocedCount,
            cat.PassedCount,
            cat.BlockedPercent,
        )
    }

    fmt.Println(strings.Repeat("─", 55))
    fmt.Printf("%-15s %8d %8d %8s %7.1f%%\n\n",
        "ОБЩИЙ ИТОГ",
        server.TotalTested,
        server.TotalBlocked,
        "",
        server.OverallPercent,
    )
}

func printWinner(result model.CheckResult) {
    var best model.ServerResult
    for _, s := range result.Servers {
        if s.OverallPercent > best.OverallPercent {
            best = s
        }
    }

    fmt.Printf("Лучшая защита: %s — %.1f%% заблокировано\n\n", best.Server.Name, best.OverallPercent)
}