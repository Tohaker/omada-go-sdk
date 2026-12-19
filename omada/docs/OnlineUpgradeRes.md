# OnlineUpgradeRes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Finished** | Pointer to **bool** | Whether the task is complete. true: The task is complete; false: The task is not complete. | [optional] 
**Success** | Pointer to **bool** | Whether the task is successful. true: The task is successful; false: The task is not successful. | [optional] 

## Methods

### NewOnlineUpgradeRes

`func NewOnlineUpgradeRes() *OnlineUpgradeRes`

NewOnlineUpgradeRes instantiates a new OnlineUpgradeRes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOnlineUpgradeResWithDefaults

`func NewOnlineUpgradeResWithDefaults() *OnlineUpgradeRes`

NewOnlineUpgradeResWithDefaults instantiates a new OnlineUpgradeRes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFinished

`func (o *OnlineUpgradeRes) GetFinished() bool`

GetFinished returns the Finished field if non-nil, zero value otherwise.

### GetFinishedOk

`func (o *OnlineUpgradeRes) GetFinishedOk() (*bool, bool)`

GetFinishedOk returns a tuple with the Finished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinished

`func (o *OnlineUpgradeRes) SetFinished(v bool)`

SetFinished sets Finished field to given value.

### HasFinished

`func (o *OnlineUpgradeRes) HasFinished() bool`

HasFinished returns a boolean if a field has been set.

### GetSuccess

`func (o *OnlineUpgradeRes) GetSuccess() bool`

GetSuccess returns the Success field if non-nil, zero value otherwise.

### GetSuccessOk

`func (o *OnlineUpgradeRes) GetSuccessOk() (*bool, bool)`

GetSuccessOk returns a tuple with the Success field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccess

`func (o *OnlineUpgradeRes) SetSuccess(v bool)`

SetSuccess sets Success field to given value.

### HasSuccess

`func (o *OnlineUpgradeRes) HasSuccess() bool`

HasSuccess returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


