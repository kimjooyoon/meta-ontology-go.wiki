{
  epochs:length,
  checkpoints:map(select(.epoch == 1 or .epoch == 10 or .epoch == 100 or
    .epoch == 500 or .epoch == 1000 or .epoch == 2000)),
  last_1000_improvement:(.[999].pre_update_mean_loss - .[1999].pre_update_mean_loss)
}
