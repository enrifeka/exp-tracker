// Command exp-tracker is a small personal expense tracker backed by SQLite.
//
//	exp-tracker [serve] [-addr 127.0.0.1:8080] [-db expenses.db] [-signup=false] [-ui react|classic]
//	exp-tracker import [-db expenses.db] [-user email] [-dry] file.csv
//	exp-tracker user list|add|passwd|email ...
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"exp-tracker/frontend"
	"exp-tracker/internal/api"
	"exp-tracker/internal/importer"
	"exp-tracker/internal/money"
	"exp-tracker/internal/store"
	"exp-tracker/internal/web"
)

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && (args[0] == "serve" || args[0] == "import" || args[0] == "user") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve(args)
	case "import":
		err = importFile(args)
	case "user":
		err = userCmd(args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gabim:", err)
		os.Exit(1)
	}
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "adresa ku dëgjon serveri")
	dbPath := fs.String("db", "expenses.db", "skedari i databazës SQLite")
	signup := fs.Bool("signup", true, "lejo krijimin e llogarive nga faqja /register")
	ui := fs.String("ui", "react", "ndërfaqja: react (SPA + /api/v1) ose classic (faqet HTML të vjetra)")
	fs.Parse(args)
	if fs.NArg() > 0 {
		return fmt.Errorf("komandë e panjohur %q; komandat janë: serve, import, user", fs.Arg(0))
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	var handler http.Handler
	switch *ui {
	case "react":
		handler = api.New(st, api.Options{AllowSignup: *signup, App: frontend.App()})
	case "classic":
		if handler, err = web.New(st, web.Options{AllowSignup: *signup}); err != nil {
			return err
		}
	default:
		return fmt.Errorf("-ui duhet të jetë react ose classic, jo %q", *ui)
	}
	log.Printf("Shpenzimet (%s): http://%s  (db: %s)", *ui, *addr, *dbPath)
	return (&http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}).ListenAndServe()
}

func importFile(args []string) error {
	fs := flag.NewFlagSet("import", flag.ExitOnError)
	dbPath := fs.String("db", "expenses.db", "skedari i databazës SQLite")
	dry := fs.Bool("dry", false, "vetëm kontrollo skedarin, mos shto asgjë")
	email := fs.String("user", "", "email-i i llogarisë ku importohen shpenzimet (s'duhet nëse ka vetëm një)")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("përdorimi: exp-tracker import [-db expenses.db] [-user email] [-dry] skedari.csv")
	}

	f, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	owner, err := importOwner(st, *email)
	if err != nil {
		return err
	}

	parsed, errs := importer.ParseCSV(f)
	rows := parsed.Rows
	currencyErrs, err := st.CheckImport(rows)
	if err != nil {
		return err
	}
	if errs = append(errs, currencyErrs...); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, " ", e)
		}
		return fmt.Errorf("%d gabime, asgjë nuk u importua", len(errs))
	}
	for _, r := range parsed.Income {
		fmt.Printf("Kapërcehet (e ardhur, jo shpenzim): rreshti %d, %s, %s, %s %q\n",
			r.Line, r.Date, money.Format(r.AmountCents, r.Currency), r.Category, r.Description)
	}
	if *dry {
		totals := map[string]int64{}
		for _, r := range rows {
			code := r.Currency
			if code == "" {
				code = money.BaseCurrency
			}
			totals[code] += r.AmountCents
		}
		fmt.Printf("OK: %d rreshta të vlefshëm\n", len(rows))
		for code, cents := range totals {
			fmt.Printf("  %s\n", money.Format(cents, code))
		}
		return nil
	}

	res, err := st.Import(owner.ID, rows)
	if err != nil {
		return fmt.Errorf("%w (asgjë nuk u importua)", err)
	}
	fmt.Printf("U importuan %d shpenzime te %s.\n", res.Inserted, owner.Email)
	if len(res.NewCategories) > 0 {
		fmt.Printf("Kategori të reja: %v\n", res.NewCategories)
	}
	return nil
}

// importOwner picks the account to import into: the one named by -user, or
// the only account if there is just one.
func importOwner(st *store.Store, email string) (store.User, error) {
	if email != "" {
		u, err := st.UserByEmail(email)
		if errors.Is(err, store.ErrNotFound) {
			return u, fmt.Errorf("nuk ka llogari me email %q", email)
		}
		return u, err
	}
	users, err := st.Users()
	if err != nil {
		return store.User{}, err
	}
	switch len(users) {
	case 0:
		return store.User{}, errors.New("nuk ka asnjë llogari; krijo një me: exp-tracker user add <email>")
	case 1:
		return users[0], nil
	}
	return store.User{}, errors.New("ka disa llogari; zgjidh njërën me -user <email>")
}

func userCmd(args []string) error {
	fs := flag.NewFlagSet("user", flag.ExitOnError)
	dbPath := fs.String("db", "expenses.db", "skedari i databazës SQLite")
	base := fs.String("base", "http://127.0.0.1:8080", "adresa e aplikacionit për reset-link")
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, `përdorimi:
  exp-tracker user [-db expenses.db] list
  exp-tracker user [-db expenses.db] add <email>              krijon llogari (pyet për fjalëkalimin)
  exp-tracker user [-db expenses.db] passwd <email>           vendos fjalëkalim të ri
  exp-tracker user [-db expenses.db] [-base URL] reset-link <email>
                                                              link (1 orë) për të vendosur fjalëkalimin në shfletues
  exp-tracker user [-db expenses.db] email <email> <i-ri>     ndryshon email-in
`)
	}
	fs.Parse(args)
	args = fs.Args()
	if len(args) == 0 {
		fs.Usage()
		os.Exit(2)
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer st.Close()

	lookup := func(email string) (store.User, error) {
		u, err := st.UserByEmail(email)
		if errors.Is(err, store.ErrNotFound) {
			return u, fmt.Errorf("nuk ka llogari me email %q", email)
		}
		return u, err
	}
	need := func(n int) {
		if len(args) != n+1 {
			fs.Usage()
			os.Exit(2)
		}
	}

	switch args[0] {
	case "list":
		users, err := st.Users()
		if err != nil {
			return err
		}
		for _, u := range users {
			pw := ""
			if !u.HasPassword {
				pw = "  (pa fjalëkalim, s'mund të hyjë)"
			}
			fmt.Printf("%d  %s  %s%s\n", u.ID, u.Email, u.CreatedAt, pw)
		}
	case "add":
		need(1)
		pw, err := readNewPassword()
		if err != nil {
			return err
		}
		u, err := st.CreateUser(args[1], pw)
		if err != nil {
			return err
		}
		fmt.Printf("U krijua llogaria %s.\n", u.Email)
	case "passwd":
		need(1)
		u, err := lookup(args[1])
		if err != nil {
			return err
		}
		pw, err := readNewPassword()
		if err != nil {
			return err
		}
		if err := st.SetPassword(u.ID, pw); err != nil {
			return err
		}
		fmt.Printf("Fjalëkalimi për %s u ndryshua.\n", u.Email)
	case "reset-link":
		need(1)
		u, err := lookup(args[1])
		if err != nil {
			return err
		}
		token, err := st.CreatePasswordReset(u.ID)
		if err != nil {
			return err
		}
		fmt.Printf("Hape këtë link brenda 1 ore për të vendosur fjalëkalimin e %s (përdoret vetëm një herë):\n%s/reset?token=%s\n",
			u.Email, strings.TrimRight(*base, "/"), token)
	case "email":
		need(2)
		u, err := lookup(args[1])
		if err != nil {
			return err
		}
		if err := st.ChangeEmail(u.ID, args[2]); err != nil {
			return err
		}
		fmt.Printf("Email-i u ndryshua: %s → %s\n", u.Email, args[2])
	default:
		fs.Usage()
		os.Exit(2)
	}
	return nil
}

// readNewPassword asks twice without echoing when run in a terminal, or reads
// a single line from stdin otherwise (for scripts).
func readNewPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("nuk u lexua fjalëkalimi: %w", err)
		}
		pw := strings.TrimRight(line, "\r\n")
		return pw, store.ValidatePassword(pw)
	}
	fmt.Fprint(os.Stderr, "Fjalëkalimi i ri: ")
	a, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if err := store.ValidatePassword(string(a)); err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "Përsërite: ")
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if string(a) != string(b) {
		return "", errors.New("fjalëkalimet nuk përputhen")
	}
	return string(a), nil
}
