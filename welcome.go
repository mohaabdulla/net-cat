package main

import (
	"fmt"
	"net"
)

func printWelcomeArt(conn net.Conn) {
	fmt.Fprint(conn, "         nnnn\n\r")
	fmt.Fprint(conn, "        dGGGGMMb\n\r")
	fmt.Fprint(conn, "       @p~qp~~qMb\n\r")
	fmt.Fprint(conn, "       M|@||@) M|\n\r")
	fmt.Fprint(conn, "       @,----.JM|\n\r")
	fmt.Fprint(conn, "      JS^\\/  qKL\n\r")
	fmt.Fprint(conn, "     dZP        qKRb\n\r")
	fmt.Fprint(conn, "    dZP          qKKb\n\r")
	fmt.Fprint(conn, "   fZP            SMMb\n\r")
	fmt.Fprint(conn, "   HZM            MMMM\n\r")
	fmt.Fprint(conn, "   FqM            MMMM\n\r")
	fmt.Fprint(conn, "| \".        |\\dS\"qML\n\r")
	fmt.Fprint(conn, "|    `.       | `' \\Zq\n\r")
	fmt.Fprint(conn, ")      \\..,|     .'\n\r")
	fmt.Fprint(conn, "\\____   )MMMMMP|   .'\n\r")
	fmt.Fprint(conn, "     `-'       `--'\n\r")
}
