package vehicles

import (
	"context"

	"github.com/Jonas-Hcr/crud-golang.git/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	DB *pgxpool.Pool
}

func (r *Repository) Create(ctx context.Context, vehicle *models.Vehicles) error {
	query := `INSERT INTO vehicles (marca, modelo, ano) VALUES ($1, $2, $3)`
	_, err := r.DB.Exec(ctx, query, vehicle.Marca, vehicle.Modelo, vehicle.Ano)
	return err
}

func (r *Repository) GetAll(ctx context.Context) ([]models.Vehicles, error) {
	query := `SELECT id, marca, modelo, ano FROM vehicles`
	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var vehicles []models.Vehicles
	for rows.Next() {
		var vehicle models.Vehicles
		if err := rows.Scan(&vehicle.ID, &vehicle.Marca, &vehicle.Modelo, &vehicle.Ano); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, nil
}

func (r *Repository) GetByID(ctx context.Context, id int) (*models.Vehicles, error) {
	query := `SELECT id, marca, modelo, ano FROM vehicles WHERE id=$1`
	row := r.DB.QueryRow(ctx, query, id)
	var vehicle models.Vehicles
	if err := row.Scan(&vehicle.ID, &vehicle.Marca, &vehicle.Modelo, &vehicle.Ano); err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *Repository) Update(ctx context.Context, vehicle *models.Vehicles) error {
	query := `UPDATE vehicles SET marca=$1, modelo=$2, ano=$3 WHERE id=$4`
	_, err := r.DB.Exec(ctx, query, vehicle.Marca, vehicle.Modelo, vehicle.Ano, vehicle.ID)
	return err
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM vehicles WHERE id=$1`
	_, err := r.DB.Exec(ctx, query, id)
	return err
}